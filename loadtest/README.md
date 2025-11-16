to run: 

```shell
# local
CLIENT_ID=ea87cc00-b44b-4f71-88f0-cd31c86ddf0b node generate-payloads.js
BASE_URL=http://localhost:8080 k6 run test.js

## prod
CLIENT_ID=fa655c01-8240-4ea4-b854-ce7840fb5ace node generate-payloads.js
BASE_URL=https://api.barelytics.io k6 run test.js

```
