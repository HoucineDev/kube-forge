```bash
# 1. Diagnose live cluster state
kubectl get pvc {{.pvc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pvc {{.pvc}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["resources"]["requests"]["storage"]="{{.size}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pvc {{.pvc}} -n {{.namespace}} -o jsonpath='{.spec.resources.requests.storage}{"\n"}'
```

**Root cause & fix:** `PersistentVolumeClaim/{{.pvc}}` was sized at `256Mi`, below workload demand. The claim is still `Pending` (unbound), and an unbound claim cannot be expanded in place, so recreating it with a `{{.size}}` request resolves the capacity shortfall.
