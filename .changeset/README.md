# Changesets

This folder holds [Changesets](https://github.com/changesets/changesets) for Pinbox.

Every pull request must add a changeset. Infra-only work may use an empty changeset.

```bash
npx changeset
# or, when the change should not bump the version:
npx changeset --empty
```

On merge to `main`, GitHub Actions opens or updates a **Version Packages** pull request. That PR updates `package.json` and `CHANGELOG.md`. It is not merged automatically, and this workflow does not publish or create a GitHub Release.
