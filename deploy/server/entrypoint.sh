#!/usr/bin/env bash
set -euo pipefail

# Wait up to 120s for k3s to emit /kube/kubeconfig.yaml on cold first boots.
for _ in $(seq 1 60); do
  if [ -s /kube/kubeconfig.yaml ]; then
    break
  fi
  sleep 2
done

if [ -s /kube/kubeconfig.yaml ]; then
  if grep -q 'https://127.0.0.1:6443' /kube/kubeconfig.yaml; then
    sed 's#https://127.0.0.1:6443#https://k3s:6443#g' /kube/kubeconfig.yaml > /tmp/kubeconfig.yaml
    export KUBECONFIG=/tmp/kubeconfig.yaml
  else
    export KUBECONFIG=/kube/kubeconfig.yaml
  fi
fi

# Non-blocking idempotent bootstrap for fresh k3s-data volumes: installs Gateway API CRDs v1.2.1
# and applies /etc/kube-forge/gateway-api.yaml (GatewayClass/envoy + Gateway/forge-gw) if absent.
if [ -n "${KUBECONFIG:-}" ] && [ -f /etc/kube-forge/gateway-api.yaml ]; then
  (
    for _ in $(seq 1 60); do
      if kubectl --kubeconfig "$KUBECONFIG" get --raw /readyz >/dev/null 2>&1; then
        break
      fi
      sleep 2
    done
    crd_count=$(kubectl --kubeconfig "$KUBECONFIG" get crd -o name 2>/dev/null | grep -c 'gateway.networking.k8s.io' || true)
    if [ "${crd_count:-0}" -lt 5 ]; then
      echo "[kf-server] installing Gateway API CRDs (v1.2.1)..."
      if curl -4 -fsSL --connect-timeout 10 --retry 5 --retry-all-errors --retry-delay 2 \
        "https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.2.1/standard-install.yaml" \
        -o /tmp/gateway-api-crds.yaml; then
        kubectl --kubeconfig "$KUBECONFIG" apply -f /tmp/gateway-api-crds.yaml >/dev/null 2>&1 || true
        rm -f /tmp/gateway-api-crds.yaml
      fi
    fi
    kubectl --kubeconfig "$KUBECONFIG" apply -f /etc/kube-forge/gateway-api.yaml >/dev/null 2>&1 || true
  ) &
fi

# Remove stale nodes left in a persisted datastore by an earlier k3s container whose node name
# differed. Only nodes that are not Ready are removed, and only once another node is Ready.
if [ -n "${KUBECONFIG:-}" ]; then
  (
    node_states() {
      kubectl --kubeconfig "$KUBECONFIG" get nodes \
        -o jsonpath='{range .items[*]}{.metadata.name}{" "}{.status.conditions[?(@.type=="Ready")].status}{"\n"}{end}' 2>/dev/null
    }
    for _ in $(seq 1 60); do
      if node_states | grep -q ' True$'; then
        node_states | awk '$2 != "True" {print $1}' | while read -r stale; do
          [ -n "$stale" ] || continue
          echo "[kf-server] removing stale node $stale"
          kubectl --kubeconfig "$KUBECONFIG" delete node "$stale" --wait=false >/dev/null 2>&1 || true
        done
        break
      fi
      sleep 2
    done
  ) &
fi

exec /usr/local/bin/kf-server
