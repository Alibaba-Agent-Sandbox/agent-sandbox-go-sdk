# Regional template build inputs

Ordinary and Layer templates use the image and build fields of the regional August CreateTemplate and UpdateTemplate operations. An ordinary create with no chosen generation sends 2. Updates preserve omission. The SDK maps source fields and steps into runtimeConfig.sandboxConfig. It sends copy, envdInject and installStorageClients inside the separate buildConfig object, preserving destination registry settings, booleans, empty updates and step order.

Go keeps its existing build struct and string literals. The zero-value create config omits the field, EmptyTemplateBuildConfig sends an empty native action object, and WithImage preserves an explicitly empty source string. The request contract retains the four documented instruction names and the enabled field on create action objects. Hosted service validation governs build combinations, command length, platform suitability and instruction arguments. Service errors retain their original request ID. The local recipe methods continue to help construct documented instructions.

The December SDK uses its own supplied contract. [Regional metadata](https://api.aliyun.com/meta/v1/products/Sandbox/versions/2026-08-20/api-docs.json) · [Go issue 51](https://github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/issues/51)
