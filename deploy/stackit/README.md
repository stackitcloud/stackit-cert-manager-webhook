# stackit-cert-manager-webhook

![Version: 1.1.2](https://img.shields.io/badge/Version-1.1.2-informational?style=flat-square) ![AppVersion: v1.1.2](https://img.shields.io/badge/AppVersion-v1.1.2-informational?style=flat-square)

A Helm chart for stackitcloud/stackit-cert-manager-webhook

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| additionalVolumeMounts | list | `[]` |  |
| additionalVolumes | list | `[]` |  |
| affinity | object | `{}` |  |
| annotations | object | `{}` | Deployment-level annotations. |
| apiService | object | `{"annotations":{}}` | Configuration for the APIService. |
| apiService.annotations | object | `{}` | APIService annotations. |
| certManager | object | `{"namespace":"cert-manager","serviceAccountName":"cert-manager"}` | Meta information of the cert-manager itself. |
| certManager.namespace | string | `"cert-manager"` | namespace where the webhook should be installed. Cert-Manager and the webhook should be in the same namespace. |
| certManager.serviceAccountName | string | `"cert-manager"` | service account name for the cert-manager. |
| extraEnv | list | `[]` | delete the next line and add your variables as in the commented example below. |
| fullnameOverride | string | `""` | Fullname override of the webhook. |
| groupName | string | `"acme.stackit.de"` | The GroupName here is used to identify your company or business unit that created this webhook. Therefore, it should be acme.stackit.de. |
| image | object | `{"pullPolicy":"IfNotPresent","repository":"ghcr.io/stackitcloud/stackit-cert-manager-webhook","tag":""}` | Image information for the webhook. |
| image.pullPolicy | string | `"IfNotPresent"` | pull policy of the image. |
| image.repository | string | `"ghcr.io/stackitcloud/stackit-cert-manager-webhook"` | repository of the image. |
| imagePullSecrets | list | `[]` |  |
| nameOverride | string | `""` | Webhook configuration. |
| nodeSelector | object | `{}` | Node selector for the webhook. |
| pki | object | `{"caCertificate":{"duration":"43800h0m0s","privateKey":{"rotationPolicy":"Always"},"renewBefore":"720h0m0s"},"servingCertificate":{"duration":"8760h0m0s","privateKey":{"rotationPolicy":"Always"},"renewBefore":"720h0m0s"}}` | Configuration for the webhook PKI (CA and serving certificates managed by cert-manager). |
| pki.caCertificate | object | `{"duration":"43800h0m0s","privateKey":{"rotationPolicy":"Always"},"renewBefore":"720h0m0s"}` | Configuration for the self-signed root CA certificate. |
| pki.caCertificate.duration | string | `"43800h0m0s"` | Duration of the root CA certificate. |
| pki.caCertificate.privateKey | object | `{"rotationPolicy":"Always"}` | Private key configuration for the root CA certificate. |
| pki.caCertificate.privateKey.rotationPolicy | string | `"Always"` | Rotation policy of the private key when the certificate is re-issued (`Always` or `Never`). |
| pki.caCertificate.renewBefore | string | `"720h0m0s"` | How long before expiry the root CA certificate should be renewed. |
| pki.servingCertificate | object | `{"duration":"8760h0m0s","privateKey":{"rotationPolicy":"Always"},"renewBefore":"720h0m0s"}` | Configuration for the webhook serving certificate. |
| pki.servingCertificate.duration | string | `"8760h0m0s"` | Duration of the webhook serving certificate. |
| pki.servingCertificate.privateKey | object | `{"rotationPolicy":"Always"}` | Private key configuration for the webhook serving certificate. |
| pki.servingCertificate.privateKey.rotationPolicy | string | `"Always"` | Rotation policy of the private key when the certificate is re-issued (`Always` or `Never`). |
| pki.servingCertificate.renewBefore | string | `"720h0m0s"` | How long before expiry the webhook serving certificate should be renewed. |
| podAnnotations | object | `{}` | Pod-level annotations. |
| podSecurityContext.runAsGroup | int | `1000` |  |
| podSecurityContext.runAsNonRoot | bool | `true` |  |
| podSecurityContext.runAsUser | int | `1000` |  |
| podSecurityContext.seccompProfile.type | string | `"RuntimeDefault"` |  |
| replicaCount | int | `1` | Replicas for the webhook. Since it is a stateless application server that sends requests you can increase the number as you want. Most of the time however, 1 replica is enough. |
| resources | object | `{}` | Kubernetes resources for the webhook. Usually limits.cpu=100m, limits.memory=128Mi, requests.cpu=100m, requests.memory=128Mi is enough for the webhook. |
| securityContext.allowPrivilegeEscalation | bool | `false` |  |
| securityContext.capabilities.drop[0] | string | `"ALL"` |  |
| securityContext.seccompProfile.type | string | `"RuntimeDefault"` |  |
| service | object | `{"port":443,"type":"ClusterIP"}` | Configuration for the webhook service. |
| service.port | int | `443` | port of the service. |
| service.type | string | `"ClusterIP"` | type of the service. |
| serviceAccount | object | `{"annotations":{},"create":true,"name":""}` | Service Account |
| serviceAccount.annotations | object | `{}` | service account annotations. Add workload-identity annotations here for WIF authentication. Ignored if create is false. |
| serviceAccount.create | bool | `true` | whether the chart creates the service account. Set to false to use an existing one, e.g. managed by Terraform. It must exist in the release namespace. |
| serviceAccount.name | string | `""` | name of the service account. Defaults to the fullname of the webhook, also if create is false. |
| stackitSaAuthentication | object | `{"enabled":false,"fileName":"sa.json","mountPath":"/var/run/secrets/stackit","secretAccessScope":"webhook","secretName":"stackit-sa-authentication"}` | Configuration for STACKIT Service Account authentication and dynamic secret RBAC scope. |
| stackitSaAuthentication.enabled | bool | `false` | enabled flag for mounting the static STACKIT Service Account key JSON. |
| stackitSaAuthentication.fileName | string | `"sa.json"` | key of the Service Account JSON within the secret. |
| stackitSaAuthentication.mountPath | string | `"/var/run/secrets/stackit"` | Path where the secret will be mounted in the pod. Must be /var/run/secrets/stackit |
| stackitSaAuthentication.secretAccessScope | string | `"webhook"` | secret access scope for dynamic SA lookup. Use "webhook" for namespace-scoped access (recommended), "issuer" to allow issuer-namespace secret lookup, or "none" to disable secret-reader RBAC when using WIF or static SA. |
| stackitSaAuthentication.secretName | string | `"stackit-sa-authentication"` | secret where the static Service Account key JSON is stored. Should be in the same namespace as the webhook since it will be mounted into the pod. |
| tolerations | list | `[]` | Tolerations for the webhook. |

