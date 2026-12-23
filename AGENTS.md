# harness — how to change it

- **An agent in `agents/` is assembled from `agents/_parts`; edit the part, never the assembled file.**
  The shared `{{…}}` blocks live once in `_parts`, and an edit made only in the assembled file is lost at
  the next assembly. After editing, run `go test ./installer -run TestAgents -update-agents`, then
  `go test ./installer` before committing.
- **A rule has one home.** Before adding one, grep the skills and parts for the rule it sharpens and replace
  that wording instead of adding a second paragraph beside it.
- **Shipping:** commit, push, tag `harness-vX.Y.Z`. What reinstalls next depends on what changed:
  - **Agents, rules and skills with no `cli/`** are plain files: `go run ./installer install --from . <names>` right away.
  - **A skill with a `cli/`** also gets its own tag prefix, and **is never reinstalled before its release workflow is
    green** (`gh run watch`): its binary exists only in the release, and an install that comes early, `--from` included,
    takes the previous one without a word. Then install with `--version <tag>`, because GitHub serves the release list
    from a 60-second cache, and check the version the binary prints.
