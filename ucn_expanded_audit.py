#!/usr/bin/env python3
"""Expanded, bounded, non-destructive UCN local testnet audit.
Only targets localhost/loopback by default. No valid transactions/blocks are submitted.
"""
import argparse, concurrent.futures, json, socket, time, urllib.request, urllib.error, ssl, sys
from datetime import datetime, timezone

PARSER = argparse.ArgumentParser(description='Expanded bounded UCN local audit (read-only/invalid payloads only)')
PARSER.add_argument('--rpc', default='http://127.0.0.1:8545')
PARSER.add_argument('--p2p-host', default='127.0.0.1')
PARSER.add_argument('--p2p-port', type=int, default=4001)
PARSER.add_argument('--timeout', type=float, default=3.0)
PARSER.add_argument('--burst', type=int, default=40, help='bounded parallel GET checks')
PARSER.add_argument('--output', default='', help='optional report file path')
args = PARSER.parse_args()

if not args.rpc.startswith(('http://127.0.0.1','http://localhost','http://[::1]','https://127.0.0.1','https://localhost','https://[::1]')):
    print('Refusing non-loopback RPC target. This audit is restricted to local node.'); sys.exit(2)

results=[]
def add(name, status, detail, ms=0): results.append({'test':name,'status':status,'detail':str(detail)[:600],'elapsed_ms':round(ms,2)})
def request(path, method='GET', body=None, headers=None, timeout=None):
    data = body if isinstance(body,bytes) else (body.encode() if isinstance(body,str) else None)
    req=urllib.request.Request(args.rpc.rstrip('/')+path, data=data, method=method, headers=headers or {})
    t=time.perf_counter()
    try:
        with urllib.request.urlopen(req, timeout=timeout or args.timeout) as r:
            return r.status, r.headers, r.read(4096), (time.perf_counter()-t)*1000
    except urllib.error.HTTPError as e:
        try: b=e.read(4096)
        except Exception: b=b''
        return e.code, e.headers, b, (time.perf_counter()-t)*1000
    except Exception as e:
        return None, {}, repr(e), (time.perf_counter()-t)*1000

def status_expected(name, path, method, body, expected, headers=None):
    code, hdr, data, ms=request(path,method,body,headers)
    ok=code in expected
    add(name,'PASS' if ok else 'FAIL',f'{method} {path}: HTTP={code}, expected={expected}; body={data!r}',ms)
    return code,hdr,data,ms

# Core availability and response sanity
for path in ['/health','/peers']:
    code,h,b,ms=request(path)
    try:
        obj=json.loads(b) if code==200 else None
        valid=(code==200 and isinstance(obj,dict))
    except Exception: valid=False
    add(f'{path} availability + JSON object','PASS' if valid else 'FAIL',f'HTTP={code}; JSON={obj if valid else b!r}',ms)
    if path=='/health' and valid:
        for field in ('height','mempool','dim','difficultyBits','peerID'):
            add(f'/health field {field}','PASS' if field in obj else 'WARN',f'value={obj.get(field)!r}')
        if isinstance(obj.get('height'),int): add('chain height nonnegative','PASS' if obj['height']>=0 else 'FAIL',obj['height'])
        if isinstance(obj.get('mempool'),int): add('mempool size nonnegative','PASS' if obj['mempool']>=0 else 'FAIL',obj['mempool'])
        if isinstance(obj.get('peerID'),str): add('peerID nonempty','PASS' if obj['peerID'] else 'WARN',obj['peerID'])

# Enumerate routes from observed prior script; all checks avoid valid write payloads
routes=['/tx','/block','/wallet/create','/wallet/restore','/wallet/load','/wallet/send']
for p in routes:
    for m in ('GET','PUT','DELETE','PATCH'):
        code,_,_,ms=request(p,m)
        expected=405
        add(f'{p} method restriction {m}','PASS' if code==expected else ('WARN' if code in (404,501) else 'FAIL'),f'HTTP={code}; expected 405 or route-unavailable',ms)

# malformed/empty/shape-invalid request bodies; never valid tx or block objects
bad_bodies=[
 ('empty',b''),('invalid json',b'{broken'),('truncated array',b'['),('null',b'null'),('empty object',b'{}'),
 ('empty array',b'[]'),('string',b'"string"'),('integer',b'123'),('boolean',b'true'),
 ('unicode junk',b'\xff\xfe'),('nested malformed',b'{"x":{"y":[1,2,]} }'),
 ('duplicate keys',b'{"amount":"0","amount":"999"}'),
 ('unexpected fields',b'{"unexpected":"field","payload":[1,2,3]}'),
]
for path in ['/tx','/block']:
    for label,body in bad_bodies:
        code,_,resp,ms=request(path,'POST',body,{'Content-Type':'application/json'})
        ok=code is not None and code>=400
        add(f'{path} body robustness: {label}','PASS' if ok else 'FAIL',f'HTTP={code}; response={resp!r}',ms)

# Header / OPTIONS / CORS review
for origin in ['https://untrusted.example','null','http://localhost:3000']:
    code,h,b,ms=request('/health','GET',None,{'Origin':origin})
    allow=h.get('Access-Control-Allow-Origin') if h else None
    add(f'CORS origin review {origin}','WARN' if allow=='*' else 'PASS',f'HTTP={code}; ACAO={allow!r}',ms)
for path in ['/health','/peers','/tx','/wallet/send']:
    code,h,b,ms=request(path,'OPTIONS',None,{'Origin':'https://untrusted.example','Access-Control-Request-Method':'POST','Access-Control-Request-Headers':'content-type'})
    add(f'OPTIONS preflight {path}','PASS' if code in (200,204,404,405) else 'WARN',f'HTTP={code}; headers={dict(h)!r}',ms)

# Path normalization and unknown route behavior, using harmless GETs
paths=['/does-not-exist','/health/','//health','/%2e%2e/health','/health?x=1','/health#fragment','/wallet','/wallet/unknown']
for p in paths:
    code,h,b,ms=request(p)
    add(f'route normalization {p}','PASS' if code in (200,400,404,405) else 'WARN',f'HTTP={code}; response={b!r}',ms)

# Request size limits probe: bounded payload to read-only /health and invalid POST; no giant payload
for size in (128,1024,8192,32768,65536):
    payload=b'X'*size
    code,h,b,ms=request('/tx','POST',payload,{'Content-Type':'application/octet-stream'},timeout=max(args.timeout,5))
    add(f'bounded payload handling {size}B','PASS' if code is not None and code>=400 else 'WARN',f'HTTP={code}; response={b!r}',ms)

# Small bounded parallel read-only burst
burst=max(1,min(args.burst,100))
def burst_one(i): return request('/health')
t0=time.perf_counter()
with concurrent.futures.ThreadPoolExecutor(max_workers=min(10,burst)) as pool:
    vals=list(pool.map(burst_one,range(burst)))
elapsed=(time.perf_counter()-t0)*1000
ok=sum(1 for code,h,b,ms in vals if code==200)
add(f'bounded parallel health burst ({burst} requests)','PASS' if ok==burst else 'WARN',f'ok={ok}/{burst}; elapsed={elapsed:.1f}ms; status_codes={[v[0] for v in vals]}')

# P2P port check (TCP only; this does not confirm protocol handshake/peer sync)
t=time.perf_counter()
try:
    with socket.create_connection((args.p2p_host,args.p2p_port),timeout=args.timeout): pass
    add('P2P TCP reachability','PASS',f'{args.p2p_host}:{args.p2p_port}',(time.perf_counter()-t)*1000)
except Exception as e: add('P2P TCP reachability','FAIL',repr(e),(time.perf_counter()-t)*1000)

counts={s:sum(1 for r in results if r['status']==s) for s in ('PASS','WARN','FAIL')}
report={'audit':'UCN expanded bounded local checks','utc':datetime.now(timezone.utc).isoformat(),'rpc':args.rpc,'p2p':f'{args.p2p_host}:{args.p2p_port}','summary':counts,'test_count':len(results),'results':results}
print('\n=== SUMMARY ===')
print(counts,'TOTAL=',len(results))
for r in results: print(f"[{r['status']}] {r['test']}: {r['detail']}")
out=args.output or f'ucn_expanded_report_{datetime.now().strftime("%Y%m%d_%H%M%S")}.json'
with open(out,'w',encoding='utf-8') as f: json.dump(report,f,ensure_ascii=False,indent=2)
print('Report saved:',out)
