#!/usr/bin/env python3
"""UCN expanded local read-only audit. Avoids wallet creation, mining, tx submission, or block submission."""
import argparse, concurrent.futures, json, os, socket, time, urllib.error, urllib.request, urllib.parse, datetime

parser=argparse.ArgumentParser(description='UCN read-only expanded audit')
parser.add_argument('--rpc',default='http://127.0.0.1:8545')
parser.add_argument('--p2p-host',default='127.0.0.1')
parser.add_argument('--p2p-port',type=int,default=4001)
args=parser.parse_args()
BASE=args.rpc.rstrip('/')
results=[]
def add(name,status,detail='',elapsed=0): results.append({'test':name,'status':status,'detail':str(detail)[:600],'elapsed_ms':round(elapsed*1000,2)})
def req(path,method='GET',body=None,headers=None,timeout=3):
    h={'User-Agent':'UCN-Local-Audit/2.0','Accept':'*'}
    if headers: h.update(headers)
    data=body
    if isinstance(body,str): data=body.encode()
    r=urllib.request.Request(BASE+path,data=data,headers=h,method=method)
    try:
        with urllib.request.urlopen(r,timeout=timeout) as x:return x.status,x.headers,x.read(4096)
    except urllib.error.HTTPError as e:return e.code,e.headers,e.read(4096)
    except Exception as e:return None,{},repr(e).encode()
def jsonobj(b):
    try:
        v=json.loads(b.decode('utf-8','replace')); return isinstance(v,dict),v
    except Exception:return False,None
# Health and consistency
for p in ['/health','/health?audit=1','//health','/health/']:
 t=time.monotonic(); code,h,b=req(p); ok,obj=jsonobj(b)
 add(f'health variant {p}', 'PASS' if code==200 and ok else 'WARN',f'HTTP={code}, json_object={ok}',time.monotonic()-t)
 if p=='/health' and ok:
  for key in ['height','mempool','dim','difficultyBits','peerID']:
   val=obj.get(key); good=(isinstance(val,int) and val>=0) if key!='peerID' else bool(val)
   add(f'health field sanity {key}','PASS' if good else 'WARN',f'value={val}')
# Public read-only endpoints
read_paths=['/peers','/mine/status','/wallet/address','/wallet/transactions','/wallet/balance','/wallet/proof','/ui/wallet.html','/']
for path in read_paths:
 t=time.monotonic(); code,h,b=req(path); add(f'endpoint response {path}','PASS' if code in (200,400,404,405) else 'WARN',f'HTTP={code}; {b[:120]!r}',time.monotonic()-t)
# Method gates, never use mutating verbs with POST on wallet/mining
for path in ['/tx','/block','/wallet/create','/wallet/restore','/wallet/load','/wallet/send','/mine/start','/mine/stop']:
 for m in ['GET','PUT','DELETE','PATCH']:
  t=time.monotonic(); code,_,_=req(path,m); add(f'method gate {path} {m}','PASS' if code in (404,405) else 'WARN',f'HTTP={code}',time.monotonic()-t)
# malformed JSON only to transaction/block submission, which must reject before state mutation
payloads=[('', 'empty body'),('{','truncated'),('[]','array'),('null','null'),('true','bool'),('0','number'),('"x"','string'),('{"x":1}','unexpected object'),('{"x":[{"y":null}]}','nested'),('{"x":"\u0000"}','escaped null'),('{"x":"é漢🙂"}','unicode'),('{"x":1,"x":2}','duplicate key')]
for endpoint in ['/tx','/block']:
 for body,label in payloads:
  t=time.monotonic(); code,_,b=req(endpoint,'POST',body,{'Content-Type':'application/json'},timeout=3)
  add(f'input rejection {endpoint} {label}','PASS' if code in (400,404,413,415,422) else 'WARN',f'HTTP={code}; body={b[:100]!r}',time.monotonic()-t)
# CORS: document policy only
for origin in ['https://audit.invalid','null','http://localhost:3000','https://example.com']:
 t=time.monotonic(); code,h,_=req('/health','GET',headers={'Origin':origin})
 acao=h.get('Access-Control-Allow-Origin','')
 add(f'CORS origin behavior {origin}','WARN' if acao=='*' else 'PASS',f'HTTP={code}; ACAO={acao!r}',time.monotonic()-t)
for path in ['/health','/peers','/tx','/wallet/send']:
 t=time.monotonic(); code,h,_=req(path,'OPTIONS',headers={'Origin':'https://audit.invalid','Access-Control-Request-Method':'POST','Access-Control-Request-Headers':'content-type'})
 add(f'CORS preflight {path}','PASS' if code in (200,204,404,405) else 'WARN',f'HTTP={code}; headers={dict(h)}',time.monotonic()-t)
# route and query handling
paths=['/not-found','/health/','//health','/%2e%2e/health','/health?x=1','/health#frag','/wallet','/wallet/no-such-route','/mine/no-such-route','/tx/']
for p in paths:
 t=time.monotonic(); code,_,b=req(p); expected=code in (200,400,404,405)
 add(f'path/query behavior {p}','PASS' if expected else 'WARN',f'HTTP={code}; body={b[:80]!r}',time.monotonic()-t)
# Bounded payload sizes, low number of probes; payloads are invalid JSON and cannot submit state
for size in [256,1024,4096,8192,16384,32768,65536]:
 body=b'{' + b' '*(size-1)
 t=time.monotonic(); code,_,b=req('/tx','POST',body,{'Content-Type':'application/json'},timeout=4)
 add(f'bounded invalid payload {size} bytes','PASS' if code in (400,413,415,422) else 'WARN',f'HTTP={code}; response={b[:100]!r}',time.monotonic()-t)
# modest parallel burst (health only)
def burst_one(i):
 t=time.monotonic(); code,_,_=req('/health',timeout=3); return i,code,time.monotonic()-t
start=time.monotonic()
with concurrent.futures.ThreadPoolExecutor(max_workers=8) as ex: burst=list(ex.map(burst_one,range(64)))
oks=sum(1 for _,c,_ in burst if c==200); elapsed=time.monotonic()-start
add('bounded parallel health burst 64 requests','PASS' if oks==64 else 'WARN',f'{oks}/64 HTTP 200; elapsed={elapsed:.3f}s; max latency={max(x[2] for x in burst):.3f}s',elapsed)
# TCP connect-only check
try:
 t=time.monotonic(); s=socket.create_connection((args.p2p_host,args.p2p_port),timeout=2); s.close(); add('P2P TCP connect','PASS','TCP connection established (protocol handshake not tested)',time.monotonic()-t)
except Exception as e:add('P2P TCP connect','WARN',repr(e))
# summary and report
summary={k:sum(1 for x in results if x['status']==k) for k in ['PASS','WARN','FAIL']}
report={'audit':'UCN expanded read-only coverage audit','utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'rpc':BASE,'p2p':f'{args.p2p_host}:{args.p2p_port}','summary':summary,'total':len(results),'results':results,'scope_note':'Non-destructive probes only. No wallet creation, wallet load, mining start/stop, transaction submission, or block submission. Consensus internals and P2P protocol handshake remain NOT TESTED.'}
name='ucn_deep_coverage_report_'+datetime.datetime.now().strftime('%Y%m%d_%H%M%S')+'.json'
with open(name,'w',encoding='utf-8') as f:json.dump(report,f,indent=2,ensure_ascii=False)
print('\n=== SUMMARY ==='); print(summary,'TOTAL=',len(results))
for x in results:
 if x['status']!='PASS': print(f"[{x['status']}] {x['test']}: {x['detail']}")
print('Report saved:',os.path.abspath(name))
