#!/usr/bin/env python3
"""Immediate, bounded, non-destructive UCN local testnet checks."""
import argparse, concurrent.futures, json, time, urllib.request, urllib.error, socket, datetime, os
p=argparse.ArgumentParser(description='UCN immediate smoke/security checks')
p.add_argument('--rpc',default='http://127.0.0.1:8545')
p.add_argument('--p2p-host',default='127.0.0.1')
p.add_argument('--p2p-port',type=int,default=4001)
p.add_argument('--output',default='')
a=p.parse_args(); base=a.rpc.rstrip('/'); checks=[]
def add(name,status,detail,elapsed=0): checks.append({'test':name,'status':status,'detail':str(detail)[:500],'elapsed_ms':round(elapsed*1000,2)})
def req(path,method='GET',body=None,headers=None,timeout=3):
 t=time.perf_counter()
 try:
  r=urllib.request.urlopen(urllib.request.Request(base+path,data=body,method=method,headers=headers or {}),timeout=timeout)
  data=r.read(8192); return r.status,data,dict(r.headers),time.perf_counter()-t
 except urllib.error.HTTPError as e:
  return e.code,e.read(8192),dict(e.headers or {}),time.perf_counter()-t
 except Exception as e:return None,str(e).encode(),{},time.perf_counter()-t
print('UCN quick audit:',base)
# Actual routes verified from source: /health, /peers, /tx, /block, wallet endpoints
for path in ['/health','/peers']:
 s,b,h,t=req(path); add(path+' availability','PASS' if s==200 else 'FAIL',f'HTTP={s}; body={b[:200]!r}',t)
for path in ['/tx','/block','/wallet/create','/wallet/restore','/wallet/load','/wallet/send']:
 s,b,h,t=req(path,'GET'); add(path+' method guard','PASS' if s in (400,403,404,405) else 'WARN',f'GET -> HTTP={s}',t)
# malformed bodies should reject, no state changes
for path in ['/tx','/block']:
 s,b,h,t=req(path,'POST',b'{not-json',{'Content-Type':'application/json'}); add(path+' malformed JSON','PASS' if s in (400,422) else 'WARN' if s is not None else 'FAIL',f'POST invalid JSON -> HTTP={s}; {b[:160]!r}',t)
# CORS observation, not a vulnerability verdict by itself
s,b,h,t=req('/health',headers={'Origin':'https://audit.invalid'}); origin=h.get('Access-Control-Allow-Origin'); add('CORS header review','WARN' if origin=='*' else 'PASS',f'Access-Control-Allow-Origin={origin!r}',t)
s,b,h,t=req('/__audit_nonexistent__'); add('unknown route handling','PASS' if s==404 else 'WARN',f'HTTP={s}',t)
# 24 lightweight concurrent GETs, only to local RPC
start=time.perf_counter()
def one(_): return req('/health',timeout=3)[0]
with concurrent.futures.ThreadPoolExecutor(max_workers=8) as ex: codes=list(ex.map(one,range(24)))
dt=time.perf_counter()-start; fails=sum(c!=200 for c in codes); add('bounded HTTP burst (24 requests/8 workers)','PASS' if fails==0 else 'WARN',f'elapsed={dt:.2f}s; non-200={fails}; codes={sorted(set(map(str,codes)))}',dt)
# TCP listener reachability
start=time.perf_counter()
try:
 with socket.create_connection((a.p2p_host,a.p2p_port),timeout=3): add('P2P TCP port reachable','PASS',f'{a.p2p_host}:{a.p2p_port}',time.perf_counter()-start)
except Exception as e:add('P2P TCP port reachable','WARN',f'{a.p2p_host}:{a.p2p_port}: {e}',time.perf_counter()-start)
summary={k:sum(x['status']==k for x in checks) for k in ['PASS','WARN','FAIL']}
report={'audit':'UCN immediate bounded checks','utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'rpc':base,'p2p':f'{a.p2p_host}:{a.p2p_port}','summary':summary,'results':checks}
out=a.output or f'ucn_quick_report_{datetime.datetime.now().strftime("%Y%m%d_%H%M%S")}.json'
with open(out,'w',encoding='utf-8') as f:json.dump(report,f,ensure_ascii=False,indent=2)
print('\n=== SUMMARY ==='); print(summary)
for x in checks:print(f"[{x['status']}] {x['test']}: {x['detail']}")
print('Report saved:',os.path.abspath(out))
