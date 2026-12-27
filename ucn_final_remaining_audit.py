#!/usr/bin/env python3
# UCN final remaining audit — safe, local-only, non-destructive checks.
# Default target is localhost. No valid transactions are submitted and no mining
# control endpoint is invoked because /mine/stop previously returned HTTP 200
# for several unexpected methods and must be reviewed from source first.

import argparse
import concurrent.futures
import json
import os
import socket
import ssl
import statistics
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime
from pathlib import Path

PASS = "PASS"
WARN = "WARN"
FAIL = "FAIL"
results = []

def record(status, name, detail=""):
    results.append({"status": status, "test": name, "detail": str(detail)[:500]})
    print(f"[{status}] {name}: {detail}")

def http_request(base, path, method="GET", body=None, headers=None, timeout=4):
    url = base.rstrip("/") + path
    data = body
    h = {"User-Agent": "UCN-Final-Audit/1.0", "Accept": "application/json"}
    if headers:
        h.update(headers)
    req = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            raw = r.read(1024 * 1024 + 1)
            return r.status, dict(r.headers.items()), raw[:1024 * 1024], None
    except urllib.error.HTTPError as e:
        raw = e.read(1024 * 1024 + 1)
        return e.code, dict(e.headers.items()), raw[:1024 * 1024], None
    except Exception as e:
        return None, {}, b"", f"{type(e).__name__}: {e}"

def json_obj(raw):
    try:
        v = json.loads(raw.decode("utf-8"))
        return isinstance(v, (dict, list))
    except Exception:
        return False

def main():
    ap = argparse.ArgumentParser(description="Safe UCN local final audit")
    ap.add_argument("--http", default="http://127.0.0.1:8545")
    ap.add_argument("--p2p-host", default="127.0.0.1")
    ap.add_argument("--p2p-port", type=int, default=4001)
    ap.add_argument("--workers", type=int, default=24)
    ap.add_argument("--timeout", type=float, default=4.0)
    ap.add_argument("--out", default="")
    args = ap.parse_args()

    base = args.http.rstrip("/")
    print("=== UCN FINAL REMAINING AUDIT ===")
    print("HTTP:", base, "| P2P:", f"{args.p2p_host}:{args.p2p_port}")
    print("Safety: local target only; no valid transaction, no mining command, no destructive payload.")
    print()

    # 1) Baseline and public read-only routes.
    status, headers, raw, err = http_request(base, "/health", timeout=args.timeout)
    if err:
        record(FAIL, "health reachable", err)
        health_ok = False
    else:
        health_ok = status == 200 and json_obj(raw)
        record(PASS if health_ok else FAIL, "health reachable and JSON", f"HTTP={status}; JSON={json_obj(raw)}")
        try:
            health = json.loads(raw.decode("utf-8"))
            if isinstance(health, dict):
                for key in ("height", "mempool", "difficultyBits", "dim", "peerID"):
                    if key in health:
                        record(PASS, f"health field {key}", health[key])
                    else:
                        record(WARN, f"health field {key}", "field absent")
        except Exception:
            pass

    for path in ("/peers", "/"):
        st, hh, rr, ee = http_request(base, path, timeout=args.timeout)
        if ee:
            record(WARN, f"read-only route {path}", ee)
        else:
            record(PASS if st in (200, 204, 301, 302, 404) else WARN,
                   f"read-only route {path}", f"HTTP={st}; JSON={json_obj(rr)}")

    # 2) HTTP security headers and CORS behavior (diagnostic, not automatic exploit verdict).
    st, hh, rr, ee = http_request(base, "/health", headers={"Origin": "https://ucn-audit-invalid.example"}, timeout=args.timeout)
    if ee:
        record(WARN, "CORS probe", ee)
    else:
        acao = next((v for k, v in hh.items() if k.lower() == "access-control-allow-origin"), None)
        if acao == "*":
            record(WARN, "CORS wildcard", "Access-Control-Allow-Origin='*'; assess RPC auth and browser-accessible sensitive routes")
        elif acao:
            record(PASS, "CORS origin handling", f"ACAO={acao}")
        else:
            record(PASS, "CORS origin handling", "No ACAO header for untrusted origin")
        for header in ("X-Content-Type-Options", "Content-Security-Policy", "Referrer-Policy"):
            value = next((v for k, v in hh.items() if k.lower() == header.lower()), None)
            record(PASS if value else WARN, f"security header {header}", value or "not present")

    # 3) Safe malformed/empty JSON tests on known data-submission routes.
    # Never submit a valid transaction or block.
    for path in ("/tx", "/block"):
        for label, payload in (
            ("empty", b""),
            ("invalid-json", b"{"),
            ("json-null", b"null"),
            ("json-array", b"[]"),
            ("wrong-type", b'{"unexpected":true}'),
        ):
            st, hh, rr, ee = http_request(
                base, path, method="POST", body=payload,
                headers={"Content-Type": "application/json"}, timeout=args.timeout
            )
            if ee:
                record(WARN, f"{path} {label}", ee)
            elif st in (400, 404, 405, 415, 422):
                record(PASS, f"{path} {label}", f"HTTP={st}")
            elif st in (200, 201, 202):
                record(WARN, f"{path} {label}", f"unexpected success HTTP={st}; inspect response")
            else:
                record(WARN, f"{path} {label}", f"HTTP={st}")

    # 4) Method policy on read-only routes only. Do not probe /mine/stop.
    for path in ("/health", "/peers"):
        for method in ("POST", "PUT", "PATCH", "DELETE"):
            st, hh, rr, ee = http_request(base, path, method=method, body=b"{}",
                                         headers={"Content-Type": "application/json"},
                                         timeout=args.timeout)
            if ee:
                record(WARN, f"method policy {path} {method}", ee)
            elif st in (405, 404):
                record(PASS, f"method policy {path} {method}", f"HTTP={st}")
            else:
                record(WARN, f"method policy {path} {method}", f"HTTP={st}; read-only route accepted unexpected method")

    # 5) URL/path normalization probes: read-only and bounded.
    paths = (
        "/health%2f", "/%2e%2e/health", "//health", "/health?x=%00",
        "/health?x=" + ("A" * 2048),
    )
    for path in paths:
        st, hh, rr, ee = http_request(base, path, timeout=args.timeout)
        if ee:
            record(WARN, f"path normalization {path[:45]}", ee)
        elif st in (400, 404, 414):
            record(PASS, f"path normalization {path[:45]}", f"HTTP={st}")
        elif st == 200:
            record(WARN, f"path normalization {path[:45]}", "normalized/accepted; verify router behavior")
        else:
            record(WARN, f"path normalization {path[:45]}", f"HTTP={st}")

    # 6) Bounded body-size boundary checks. Only malformed JSON to /tx.
    for size in (1024, 8192, 32768, 65536, 131072):
        payload = b"{" + (b"A" * max(0, size - 1))
        st, hh, rr, ee = http_request(
            base, "/tx", method="POST", body=payload,
            headers={"Content-Type": "application/json"}, timeout=args.timeout
        )
        if ee:
            record(WARN, f"body boundary {size}B", ee)
        elif st in (400, 413, 415, 422):
            record(PASS, f"body boundary {size}B", f"HTTP={st}")
        else:
            record(WARN, f"body boundary {size}B", f"HTTP={st}; confirm bounded parsing and request limits")

    # 7) Read-only concurrency and latency.
    latencies = []
    failures = []
    def one_health(_):
        t0 = time.perf_counter()
        st, hh, rr, ee = http_request(base, "/health", timeout=args.timeout)
        elapsed = (time.perf_counter() - t0) * 1000
        if ee or st != 200 or not json_obj(rr):
            failures.append(ee or f"HTTP={st}")
        latencies.append(elapsed)
        return st
    count = max(8, min(args.workers * 2, 64))
    try:
        with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
            list(ex.map(one_health, range(count)))
        if failures:
            record(WARN, f"concurrent health {count} requests", f"{len(failures)} errors; first={failures[0]}")
        else:
            record(PASS, f"concurrent health {count} requests",
                   f"all succeeded; avg={statistics.mean(latencies):.1f}ms; max={max(latencies):.1f}ms")
    except Exception as e:
        record(WARN, "concurrent health", f"{type(e).__name__}: {e}")

    # 8) P2P TCP reachability and clean connection churn. No protocol payload is sent.
    tcp_ok = 0
    tcp_errors = []
    for i in range(12):
        try:
            with socket.create_connection((args.p2p_host, args.p2p_port), timeout=args.timeout):
                tcp_ok += 1
        except Exception as e:
            tcp_errors.append(f"{type(e).__name__}: {e}")
    if tcp_ok == 12:
        record(PASS, "P2P TCP connect/close x12", "all connections opened and closed cleanly")
    elif tcp_ok:
        record(WARN, "P2P TCP connect/close x12", f"{tcp_ok}/12; {tcp_errors[:1]}")
    else:
        record(FAIL, "P2P TCP connect/close x12", tcp_errors[:1])

    # 9) Explicitly deferred items that require source review or multi-node setup.
    record(WARN, "mining control endpoint /mine/stop", "NOT RE-TESTED: prior unexpected HTTP 200 responses; source review required before further probing")
    record(WARN, "multi-node P2P synchronization", "NOT TESTED: requires at least two independently running UCN nodes")
    record(WARN, "transaction signature/nonce/balance invariants", "NOT TESTED: requires protocol-specific valid fixtures and isolated test wallet")
    record(WARN, "consensus fork/reorg and Byzantine behavior", "NOT TESTED: requires multi-validator test environment")
    record(WARN, "cryptographic implementation and key handling", "NOT TESTED: requires source and crypto test vectors")
    record(WARN, "economic contract and collateral logic", "NOT TESTED: planned after security test phase")

    counts = {s: sum(1 for r in results if r["status"] == s) for s in (PASS, WARN, FAIL)}
    report = {
        "timestamp_local": datetime.now().astimezone().isoformat(),
        "target_http": base,
        "target_p2p": f"{args.p2p_host}:{args.p2p_port}",
        "scope": "safe local-only, non-destructive final remaining audit",
        "summary": counts,
        "total": len(results),
        "results": results,
        "limitations": [
            "This script is not a penetration-test certification.",
            "No valid transaction or block was submitted.",
            "No mining control endpoint was invoked.",
            "Consensus, cryptography, wallet custody and multi-node sync need source/config-specific tests."
        ]
    }
    filename = args.out or f"ucn_final_remaining_report_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
    Path(filename).write_text(json.dumps(report, indent=2, ensure_ascii=False), encoding="utf-8")
    print("\n=== SUMMARY ===")
    print(counts, "TOTAL=", len(results))
    print("Report saved:", str(Path(filename).resolve()))

if __name__ == "__main__":
    main()
