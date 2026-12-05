# harness — how to change it

- **An agent in `agents/` is assembled from `agents/_parts`; edit the part, never the assembled file.**
  The shared `{{…}}` blocks live once in `_parts`, and an edit made only in the assembled file is lost at
  the next assembly. After editing, run `go test ./installer -run TestAgents -update-agents`, then
  `go test ./installer` before committing.
- **A rule has one home.** Before adding one, grep the skills and parts for the rule it sharpens and replace
  that wording instead of adding a second paragraph beside it.
- **Shipping:** commit, push, tag `harness-vX.Y.Z`, then reinstall with
  `go run ./installer install --from . <names>`.
  A skill with a CLI also gets its own tag prefix; once its release workflow is green, reinstall it with
  `--version <tag>`, because GitHub serves the release list from a 60-second cache and a plain install
  in that window still takes the previous release.
