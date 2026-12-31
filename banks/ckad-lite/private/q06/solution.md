```bash
# 1. Diagnose live cluster state
kubectl get job {{.job}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get job {{.job}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"].pop("selector",None); [l.pop(k,None) for l in (o["metadata"].get("labels",{}), o["spec"]["template"]["metadata"].get("labels",{})) for k in ("controller-uid","job-name","batch.kubernetes.io/controller-uid","batch.kubernetes.io/job-name")]; o["spec"]["completions"]={{.completions}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.spec.completions}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` was configured with `completions: 1`. Because Job completion counts are immutable, replacing the Job with `completions: {{.completions}}` (and dropping the auto-generated selector and controller labels so the API server regenerates them) executes all required batch runs.
