# Contributing

All you need is a computer with Go installed, and a Replicated account to test with.

### Design

Use the Vendor v3 client for application operations across KOTS, Embedded Cluster, kURL, and Helm.

## Releasing

In order to release a new version of this CLI, you will need to have `dagger`.

There's a `make` target that will work if you have a couple of specific environment variables set:

```bash
export GITHUB_TOKEN=<your github token>
export OP_SERVICE_ACCOUNT_PRODUCTION=<your onepassword service account production>
```

Then you can run `make release version=x.y.z` to create a new release.
You can also replace `x.y.z` with `major`, `minor`, or `patch` to bump the version accordingly.

So, to ship a patch release, you would run `make release version=patch`.
