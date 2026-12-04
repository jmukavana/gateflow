# Contributing to GateFlow

We welcome contributions that maintain GateFlow's engineering, security, and maintainability standards.

## Development Standards
- **Idiomatic Go:** Keep functions cohesive, pass `context.Context` first, handle errors explicitly, avoid global mutable state, and prevent goroutine leaks.
- **Laravel for Go Conventions:** Follow the framework's resource-oriented handler conventions (`handlers/`), place reusable multi-step domain operations in `actions/`, define `auth.Ability[models.User]` policies alongside models, and register all migrations, jobs, and scheduled tasks explicitly.
- **Multi-Tenant Security:** Never trust client-supplied `organization_id` or `project_id`. Always authorize via policies returning `404` on cross-tenant access, and add regression tests for every new endpoint.
- **Frontend:** TypeScript strict mode, Inertia `<Form>` / `<Link>`, full Light & Dark mode Tailwind v4 classes, no hardcoded analytics data.

## Pull Request Checklist
Before opening a PR, verify every check passes locally:
```bash
make fmt
make vet
make check
make test-race
make build
```
