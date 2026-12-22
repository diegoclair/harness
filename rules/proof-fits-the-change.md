# Proof fits the change

- **Before any check, one question: what can this change break, and which check would see it?** A check with no answer is not run. The reach decides, never the size of the diff: one line in shared code reaches far, forty lines of copy reach nothing.
- **Words alone** (an e-mail's sentence, a label, a doc) run the test that reads them, and one look when they are rendered. No whole suite, no journey, no container.
- **Code runs what depends on it**, read from the dependency graph by the project's scoped check, never a wide run out of habit and never a list from memory.
- **The whole suite is for what everything stands on**: a schema change, a shared contract or library, the composition root, the build, the test tooling itself. Once, on the tree that ships.
- **An end-to-end journey runs when its own flow changed**, or the code that runs journeys did.
- **What already passed on the same code is not run again**, by nobody: a reviewer reads that result and spends its time on what no one proved. After a fix, only what the fix reaches runs again.
- **Infrastructure is shared before it is multiplied**: one database server with a database per test, one browser with a context per case. A container or a browser per package, state or agent is a defect to fix.
- **Where the project has a queue for its checks, every check is asked of it**, a subagent's included: one run outside it slows everyone inside. Its docs name the command. The session hands over the check, keeps working and reads one answer, with no log to watch and no `sleep`.
- **A check that waits longer than it runs is a signal**: narrow it or fix what made it slow, and never queue a wider one behind it.
- The report names what ran and what was left out, with the reason in a few words.
- A subagent that runs checks gets this rule in its prompt.
