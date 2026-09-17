# FinCard Cognito Pre-Token Worker

AWS Lambda worker for the FinCard Cognito Pre Token Generation V2_0 trigger. It copies Cognito's native group membership into a colon-free `groups` JWT claim that API Gateway can forward as `X-User-Roles`.

The worker is stateless. It does not validate JWTs, make Cognito API calls, define authorization rules, or persist data.

## Architecture

```text
Cognito authentication
  -> Pre Token Generation V2_0
  -> fincard-cognito-pre-token-worker
  -> adds groups to the ID token and access token
  -> Cognito issues JWTs
  -> API Gateway HTTP API
  -> $context.authorizer.claims.groups
  -> X-User-Roles
```

The handler copies `request.groupConfiguration` to response `groupOverrideDetails`. This is required to retain Cognito's native group behavior and the `cognito:groups` claim.

## Claim behavior

| Cognito `groupsToOverride` | Added `groups` claim |
| --- | --- |
| `["customer"]` | `"customer"` |
| `["customer", "admin"]` | `"customer,admin"` |
| `[]` or missing | omitted |

Group order and values are preserved exactly as Cognito supplies them. The worker does not sort, trim, deduplicate, or interpret groups. The native claim is not renamed, replaced, or suppressed.

The trigger must use event version `V2_0` so the claim is added to both ID and access tokens. The existing User Pool must support access-token customization through its Cognito feature plan.

## Requirements

- Go 1.25.x
- Node.js and AWS CDK CLI v2
- AWS credentials for synthesis/deployment
- `CDK_DEFAULT_ACCOUNT` and `CDK_DEFAULT_REGION`
- Existing SSM parameter `/fincard/<environment>/cognito/user_pool_id`

The values in `config/*.env.example` are examples only. Do not commit credentials or tokens.

## Test

```bash
go test ./...
```

The CI-equivalent test command writes coverage to `dist/coverage.out`:

```bash
bash scripts/ci/test.sh
```

## Build and package

```bash
bash scripts/ci/build.sh
```

This produces:

- `dist/bootstrap`: Linux/amd64 Lambda executable
- `dist/function.zip`: deployable archive with `bootstrap` at its root

## Synthesize and deploy

```bash
bash scripts/ci/synth.sh dev
bash scripts/ci/deploy.sh dev
```

Use `prod` instead of `dev` for production. The stack creates only the Lambda, its basic logging role, and a Cognito-scoped invocation permission. It imports the existing pool ID through the environment-specific SSM parameter, exports the Lambda ARN for `fincard-infra`, and never creates a User Pool.

## Configure the existing User Pool

The User Pool and its trigger configuration are owned by `fincard-infra`. This worker exports its Lambda ARN as:

```text
fincard-cognito-pre-token-worker-arn-<environment>
```

The Cognito CloudFormation template imports this value and configures `PreTokenGenerationConfig` with event version `V2_0`. Deploy the worker stack before the corresponding Cognito stack so the export exists. Do not use a partial `aws cognito-idp update-user-pool` command because omitted pool settings can be reset.

For a new environment, deploy the base Cognito stack first so its User Pool ID is available in SSM, deploy this worker, and then update the Cognito stack with the trigger configuration.

## DEV verification

1. Deploy the DEV worker, then deploy the DEV `fincard-infra` Cognito stack.
2. Confirm the stack created no new Cognito User Pool.
3. Authenticate a user in the `customer` group and obtain fresh tokens after the trigger is enabled.
4. Decode the tokens locally and confirm both claims are present:

   ```json
   {
     "cognito:groups": ["customer"],
     "groups": "customer"
   }
   ```

5. Authenticate a user whose Cognito group order is `customer`, `admin`; confirm `groups` is `customer,admin`.
6. Authenticate a user with no groups; confirm authentication succeeds and `groups` is absent.
7. Call the HTTP API and confirm the backend receives `X-User-Roles: customer`.
8. Confirm a user without an applicable role receives `403` on role-protected endpoints.
9. Review Lambda errors and duration without logging or retaining complete JWTs.

## Rollback

Remove the Pre Token Generation trigger from `fincard-infra` and deploy that change before deleting the worker stack. CloudFormation prevents deletion of the worker ARN export while the Cognito stack imports it. Confirm authentication still works before removing the Lambda.
