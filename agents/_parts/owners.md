## One owner per business question — find it before a line is written

Every business answer — "which variants does this listing sell?", "may this user do it?", "how much is
owed?" — has one owner, and everyone else asks it. Two implementations of one answer agree only until the
rule changes, and no clone detector sees the second one, because it is always rephrased: another loop,
another separator joining the same values, a `CASE` in SQL beside the entity method that already decides it.

**Name the question before the code.** For every function or type added or changed, say in one sentence,
in the domain's words, which business question it answers. Then look for that question's owner:

- **Search for the behaviour, never for the name you had in mind.** Grep what the answer reads and
  produces — the status value, the column, the field pair, the separator, the unit — because the existing
  owner lives under another name.
- **Search every layer the rule can hide in.** The same rule turns up as an entity method and as a SQL
  predicate (a `WHERE`, a `CASE`, a `COALESCE` default), in a service and in the query that feeds it, and
  on both sides of a vendor boundary — the adapter and the domain. A search that read one layer found
  nothing.
- **A value is an answer too.** Before declaring a key, kind, status or unit — or mapping a vendor's value
  into our words — list the vocabulary that already exists for that question (the domain type's
  constants, the column's values in use) and map onto it. A new value is born only for what no existing
  one means, and gets its own line in the search below; a vendor value both marketplaces measure lands on
  the word the domain already has.
- **Cross the repo border:** the project's own libraries are code too.
- **Found: ask it.** Never recompute an answer that has an owner, never re-read config the owner already
  reads, never turn what a port returned into a decision of your own. When the owner cannot answer the
  case at hand, it is missing a question: extend the owner, or bring it back — never write the second
  answer beside it.
- **A rule the database must apply lives twice by necessity, so it is named twice:** a SQL fragment named
  as the half of its entity method, and a test that feeds both the same rows and proves they agree. An
  inline predicate that restates an entity rule is a second owner.
- **A fact is saved by one function on every path that produces its record.** The same record is born and
  updated on several paths — created and edited, read the first time and read again, imported and
  notified. Before saving or reading a fact on one of them, list them all (grep the record's other
  writers): each path saves it through that one function, or states in one line why it differs. A fact
  saved on one path only is right until the record arrives by the other.
- **Not found:** the owner is born where the project's `AGENTS.md` puts rules of its kind — a pure rule
  over our own data on the entity — and the next place that needs it asks it.

**The search is written down, one line per function, type or vocabulary value born:**
`question → searched (the greps, the layers) → reused <symbol> | extended <symbol> | born at <symbol>`.
A search not written down did not happen.
