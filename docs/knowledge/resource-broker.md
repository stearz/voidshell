---
okf_version: "0.2"
---

# Workspace resource broker

This proposal is tracked in [issue #62](https://github.com/stearz/voidshell/issues/62).
Voidshell does not currently provide a broker. Installing a client in the
workspace image grants no access to external services.

Start with read-only Git fetches for a single repository. Deny requests by
default, including when identity, pod liveness or policy cannot be verified.
Recheck the grant on every operation. A new pod with the same workspace name
must establish its own identity.

## Proposed resource access

Keep default service-account token automount disabled. A separate broker would
authenticate each workspace with a short-lived workload identity and look
up its grants from Voidshell's authenticated owner and the current pod UID.
Treat the workspace selector, source IP, and caller-provided ownership fields
as insufficient proof of identity. One bootstrap option is a pod-bound
projected service-account token with a dedicated broker audience. The broker
would validate it with Kubernetes TokenReview, then resolve the verified pod
UID against a trusted record created by Voidshell. Short-lived workload mTLS
is another option. End access on workspace deletion and record the owner,
pod UID, resource, operation, and outcome in audit logs.

| Resource | Initial grant |
| --- | --- |
| GitHub | Brokered Git HTTPS clone and fetch for one repo. Add push to a workspace branch and PR creation as separate grants. Keep the GitHub App key and installation token on the broker. |
| Containers | Submit builds to an isolated BuildKit worker with an approved output repository and build limits. Use a disposable worker for container execution when needed. |
| Kubernetes | Broker read-only status and logs for a dedicated namespace. Use a PR and GitOps for shared deployments. Route preview workloads to a dedicated namespace or cluster with narrow RBAC and admission policy. |
| Other services | Apply the same grant to an explicit dataset, bucket prefix, or API operation. Supply model auth through a provider gateway where the client supports it. |

Enforce write scope at the receiving service as well. Protect deployment
branches with GitHub rulesets, keep privileged workflows and secrets
inaccessible to agent-controlled changes, and give preview workloads separate
identities from shared deployments.

The broker performs operations with upstream credentials. When a native client
requires a direct credential, use an expiring, resource-scoped one and assume
the workspace can copy and use it until expiry or revocation. A GitHub credential
helper that returns a token exposes it to the workspace. A personal SSH agent
socket, a host Docker socket, and an admin kubeconfig would each grant authority
beyond the intended workspace. Keep broker credentials out of persistent homes,
images, and operation logs.

References [Kubernetes ServiceAccount token administration](https://kubernetes.io/docs/reference/access-authn-authz/service-accounts-admin/),
[GitHub App installation tokens](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app),
[BuildKit remote driver](https://docs.docker.com/build/builders/drivers/remote/),
[Kubernetes RBAC guidance](https://kubernetes.io/docs/concepts/security/rbac-good-practices/),
and [SPIFFE workload identity](https://spiffe.io/docs/latest/spiffe-about/overview/).
