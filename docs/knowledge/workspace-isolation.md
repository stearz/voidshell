---
okf_version: "0.2"
---

# Workspace runtime and isolation

## Workspace runtimes

Each workspace pod can run under a cluster-provided Kubernetes RuntimeClass.
An empty `workspace.runtimeClassName` leaves the pod field unset so Kubernetes
uses the cluster default. Set it to `gvisor` for an installed gVisor class that
uses the `runsc` handler, or to an installed Kata class for VM-backed workspaces.
Configure eligible workers and runtime overhead on the class. Voidshell
passes an explicit name to Kubernetes for both session backends and requires
the selected class on pod creation and reuse.
[Kubernetes RuntimeClass](https://kubernetes.io/docs/concepts/containers/runtime-class/)
· [gVisor containerd configuration](https://gvisor.dev/docs/user_guide/containerd/configuration/)
· [Kata installation](https://github.com/kata-containers/kata-containers/blob/main/docs/installation.md)

Before switching, drain sessions and recreate old pods while retaining their
PVCs. With a new session open, inspect the pod's `spec.runtimeClassName` and
verify the runtime sandbox on its assigned worker. Exercise shell, file transfer,
local forwarding, persistent volume remount, and disconnect cleanup with the
deployed runtime, CNI, and storage driver.

The workspace runtime adds isolation on the worker. Network reach and external
privileges are separate controls. Set workspace CPU, memory, and
storage defaults and quotas in the guest namespace to limit resource use.
The chart's proxy NetworkPolicy
covers the SSH proxy, and direct SSH adds workspace ingress restrictions.
Configure and test workspace-specific egress in the guest namespace, including
DNS, the resource broker, and any approved package and model endpoints.
Use namespace admission policy to require the approved class if every pod
in the namespace must use that runtime. [Kubernetes NetworkPolicy](https://kubernetes.io/docs/concepts/services-networking/network-policies/)
