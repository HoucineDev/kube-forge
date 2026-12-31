#!/usr/bin/env python3
"""Live 3-phase lab check against a running kube-forge stack (`./kf up`).

The offline Go tests grade labs against a mock kubectl. This script proves each lab on the
real cluster instead. For every lab it:
  1. grades the freshly seeded (broken) state,
  2. runs the official solution inside the kf-server container,
  3. grades again and expects every check to pass.

Usage:
  python3 scripts/live_lab_check.py <bank-id> [question-id ...]
  python3 scripts/live_lab_check.py ckad-lite
  python3 scripts/live_lab_check.py cka-lite q06 q07

Without question ids the bank's normal exam draw is used. Each lab prints one JSON line;
the last line is a summary. Exit code is 1 when any lab fails.

WARNING: this resets the current session and wipes all lab namespaces in the cluster.
Environment: KF_URL (default http://127.0.0.1:8090), KF_SERVER_CONTAINER.
"""
import json, os, re, subprocess, sys, time, urllib.error, urllib.request

BASE = os.environ.get("KF_URL", "http://127.0.0.1:8090").rstrip("/")
HDR = {"Origin": BASE, "Content-Type": "application/json"}
CONTAINER = os.environ.get("KF_SERVER_CONTAINER", "kube-forge-kf-server-1")

def api(method, path, body=None, timeout=300):
    req = urllib.request.Request(BASE + path, method=method, headers=HDR,
                                 data=json.dumps(body).encode() if body is not None else None)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            return json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        return {"error": f"HTTP {e.code}: {e.read()[:300].decode(errors='replace')}"}

def bash_blocks(md):
    return "\n".join(re.findall(r"```(?:bash|sh|shell)\n(.*?)```", md, flags=re.S))

def run_solution(script):
    try:
        p = subprocess.run(["docker", "exec", "-i", "-e", "KUBECONFIG=/tmp/kubeconfig.yaml", CONTAINER,
                            "timeout", "150", "bash", "-s"],
                           input=script, capture_output=True, text=True, timeout=180)
    except subprocess.TimeoutExpired:
        return 124, "solution timed out after 180s"
    return p.returncode, (p.stdout + p.stderr)[-600:]

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print(__doc__); return 2
    bank, ids = sys.argv[1], sys.argv[2:]
    api("DELETE", "/api/session")
    body = {"bankId": bank, "mode": "training", "seed": "a1b2c3"}
    if ids: body["questionIds"] = ids
    s = api("POST", "/api/session/start", body, timeout=900)
    if "error" in s: print("START FAILED", s); return 2
    seeded = {x["id"]: x for x in s.get("seeded", [])}
    results = []
    for qid in s["questionIds"]:
        r = {"id": qid, "seed_ok": seeded.get(qid, {}).get("ok", True)}
        if not r["seed_ok"]: r["seed_out"] = seeded[qid].get("output", "")[-300:]
        pre = api("POST", f"/api/questions/{qid}/check")
        r["pre"] = f'{pre.get("earned")}/{pre.get("total")} {pre.get("verdict")}'
        sol = api("GET", f"/api/questions/{qid}/solution")
        script = bash_blocks(sol.get("markdown", ""))
        if not script.strip():
            r["post"] = "no-solution-script"; results.append(r); print(json.dumps(r), flush=True); continue
        rc, out = run_solution(script)
        r["sol_rc"] = rc
        post = {}
        for _ in range(4):  # allow rollouts / probes to settle
            post = api("POST", f"/api/questions/{qid}/check")
            if post.get("verdict") == "pass" or post.get("earned") == post.get("total"): break
            time.sleep(8)
        r["post"] = f'{post.get("earned")}/{post.get("total")} {post.get("verdict")}'
        if post.get("earned") != post.get("total"):
            r["failed_checks"] = [f'{c["id"]}: {c.get("message","")[:120]}' for c in post.get("checks", []) if not c.get("passed")]
            r["sol_tail"] = out[-400:]
        results.append(r); print(json.dumps(r), flush=True)
    ok = sum(1 for r in results if r["post"].split()[0].split("/")[0] == r["post"].split()[0].split("/")[-1] and "no-solution" not in r["post"])
    print(f"SUMMARY {bank}: {ok}/{len(results)} labs pass after solution; seed failures: {[r['id'] for r in results if not r['seed_ok']]}")
    api("DELETE", "/api/session")
    return 0 if ok == len(results) else 1

if __name__ == "__main__":
    sys.exit(main())
