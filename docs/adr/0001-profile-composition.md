# ADR 0001: Profile composition for envp 2.0

- Status: Proposed
- Date: 2026-12-18
- Deciders: @sunggun-yu

## Context

Real configs repeat a lot. One working config has 142 profiles in 13 groups, about 250 anchor references to shared init scripts and 117 anchor merges of single env entries. Inside a group, most profiles share the same env names and the same two init scripts; only a few values such as `PROJECT_ID`, `CLUSTER_NAME` and `REGION` change.

YAML anchors handle this inside one file, but they are invisible to envp. envp can't validate them, can't show where a value came from, and its own writes have damaged them in the past.

Two more needs come from how envp is used in 2.0:

- **Combining profiles at run time.** `envp eks.account-1 gke.project1 -- ls -la` and `envp start eks.account-1 gke.project1` should apply several profiles at once.
- **One profile for humans and agents.** An agent runs the same profile as a person, and gets less privilege by adding a restricting profile to the chain, for example `envp eks.prod agent.readonly -- kubectl get pods`.

An earlier idea, inheritance from parent to child profiles (issue #6), never shipped.

## Constraints already agreed

1. Nested profiles stay, with a depth limit.
2. Nothing is inherited implicitly. A group has no `defaults:` or similar block that applies to all of its children.
3. Profiles can be chained on the command line.
4. A profile's `use:` is a shortcut for a chain: it pulls other profiles in, as if they came first on the command line.
5. There is no top-level `scripts:` block.
6. YAML anchors keep working in a single file, and every valid 1.x config keeps loading.

## Options

### A. Named init-scripts, referenced by path

A profile names its init-script entries. Another profile references a single entry by path.

```yaml
profiles:
  gke:
    defaults:
      init-script:
        - name: gke-login
          run: |
            gcloud auth print-access-token >/dev/null 2>&1 || gcloud auth login
    dev-cluster-001:
      env:
        - name: AAA
          value: aaa
      init-script:
        - name: login            # optional label, like a GitHub Actions step
          use: gke.defaults.gke-login
```

- Pro: you can reuse one script without taking the rest of a profile.
- Con: there are two kinds of `use:`, one for a profile and one for a script. A script path such as `gke.defaults.gke-login` looks like a profile name, so it can be confused with one.
- Con: every reusable script needs a name, which is more to keep consistent.

### B. `use:` pulls in whole profiles (preferred)

There is one kind of reuse. `use:` lists other profiles, and their env and init-scripts are applied before the profile's own fields, exactly like a chain.

```yaml
profiles:
  gke:
    defaults:
      env:
        - name: REGION
          value: us-east4
      init-script: |
        gcloud auth print-access-token >/dev/null 2>&1 || gcloud auth login
    dev-cluster-001:
      use: gke.defaults        # applied first, so REGION can be overridden below
      env:
        - name: AAA
          value: aaa
```

`envp gke.dev-cluster-001 -- cmd` then behaves the same as `envp gke.defaults gke.dev-cluster-001 -- cmd`.

- Pro: one rule covers both the command line and the file. A chain and `use:` merge the same way, with one engine and one set of tests.
- Pro: no script names or IDs, and no new top-level keys.
- Pro: it fits agents. `agent.readonly` is an ordinary profile that a person, an agent's chain or a `use:` can pull in.
- Con: to share one script you have to make a small profile that holds only that script. That is still a normal profile, so it shows in `list` and can be run on its own.

Option B is the preferred direction as of 2026-12-18. The rest of this ADR assumes it.

## Merge rules

- **Order.** Profiles apply left to right on the command line. Within one profile, its `use:` entries apply first, in the order they are listed, and the profile's own fields apply last.
- **env.** Variables merge by name, and the last value wins.
- **Removing variables.** `unset:` removes variables set by something earlier in the chain, for example session tokens in an agent overlay.
- **Init-scripts.** All env is merged and resolved before any init-script runs. Scripts then run in merge order. This rule is under review: see open question 9.
- **Runs as written.** envp doesn't deduplicate. If a profile is reached more than once, for example because `a` and `b` both use `gke.defaults`, it is applied each time, and its init-scripts run each time. Whether to repeat a base is the user's call, and init-scripts should be safe to rerun, as the `gcloud auth print-access-token || gcloud auth login` pattern already is.
- **desc.** A profile's description is never inherited.
- **Checks.** `validate` reports `use:` cycles, missing targets, and chains or nesting deeper than the limit.
- **Tracing.** `show --resolve` reports which profile each variable came from. Because chains run as written, a repeated base re-applies its env too: if `a` uses `gke.defaults` and overrides `REGION`, and `b` uses `gke.defaults` without overriding it, `envp a b` ends with the default `REGION`. `show --resolve` should make that visible.
- **ENVP_PROFILE.** It shows the chain as `a + b`. Starting envp inside an envp shell still appends with `>`.

## Open questions

1. **Script-level reuse.** Is B enough, or is option A's single-script `use:` needed later?
2. **`use:` shape.** Accept both a string (`use: gke.defaults`) and a list (`use: [gke.defaults, corp.proxy]`), like `init-script` accepts both today?
3. **Reserved keys.** `use` and `unset` become profile fields, so a 1.x child profile named `use` or `unset` would conflict. Should 1.x print a warning for such names, so people can rename them before 2.0?
4. **Helper profiles.** Should a profile that exists only to be used (like `gke.defaults`) be marked, for example with `hidden: true` or a leading `_`, so it stays out of `list` and can't be run alone? Or is that just a naming convention?
5. **Depth limit.** How deep can nesting go (for example 3 levels), and how long can a `use:` chain get (for example 5)?
6. **Relative names.** Can `use:` refer to a sibling by a relative name (`use: defaults` inside `gke`), or always by the full dotted name?
7. **Dropping a script.** Should a profile be able to skip an init-script it gets through `use:`, or is a smaller helper profile the answer?
8. **Release.** Does this land in 2.0.0 together with command-line chaining, or does chaining ship first and `use:` in 2.1? The review suggests shipping them together, because their merge rules interact (question 9).

### From the 2026-12-18 review

9. **Chaining profiles of the same shape.** `eks.*` and `gke.*` both set `CLUSTER_NAME` and `KUBECONFIG`, and both init-scripts read them. If all env is merged before any script runs, `envp eks.x gke.y` runs the EKS login with the GKE cluster's values. Options:
    - (a) Keep the rule. Chaining only works for profiles whose variable names don't overlap, and `validate` warns when a later profile overrides a variable an earlier profile's script reads.
    - (b) Each profile named on the command line, together with everything it pulls in with `use:`, is one unit. Each unit's scripts run with the env built up to and including that unit, and the command gets the final env. This means `envp a b` and `b: {use: a}` are no longer the same: in the chain, `a`'s scripts don't see `b`'s values.

    Either way, the command sees one `KUBECONFIG`, the last one. Having both clusters' contexts would need more, such as appending to path-list variables, and can wait.
10. **Late binding.** A base like `gke.defaults` holds derived values (`KUBECONFIG: ~/.kube/gke-${PROJECT_ID}-${CLUSTER_NAME}`) that refer to variables only the child sets. That needs:
    - merging the unresolved values first, then resolving
    - resolving by dependency between variables, not by list order, with a cycle as an error
    - a reference to a variable nothing sets reported by `validate` (and a warning or error at run time, not an empty string)
    - `$(...)` resolving after the plain variables it uses

    Today's resolver handles one step ahead and silently gives an empty string for two. This builds on how values are read, so it starts after #211, which keeps values as written (1.7.0 changed `1.30` to `1.3`).
11. **Making the overlay stick for agents.** An agent types its own chain, so it can leave `agent.readonly` off, and `unset:` can't undo files an init-script already wrote. Proposal:
    - `ENVP_OVERLAY=agent.readonly`, set once by the agent harness, appends those profiles to every chain.
    - An optional `require-overlay: true` on a profile such as `eks.prod` refuses to run it without one.

    The documented way to restrict is a different identity (`AWS_PROFILE` for a read-only role), with `unset:` for cleanup. None of this is a security boundary, but it makes the restriction opt-out instead of opt-in. Should this go into #208?
12. **Helper profile marker (refines question 4).** `gke.defaults` can't resolve on its own, so a field (`abstract: true` or `hidden: true`) is safer than a leading `_`, which existing names may already use. With the marker, `validate` skips its unresolved-reference check, running it alone fails clearly, and `list` hides it unless `--all` is given.
13. **1.x reading a 2.0 file.** 1.x treats `use: gke.defaults` as a child profile and fails with an unclear error. Options:
    - Add a top-level `version: 2`, required for 2.0-only fields.
    - Ship a 1.x patch before 2.0 that fails with "this config needs envp 2.x".
    - Have 2.0 ignore `default:` with a warning.

Review suggestions for earlier questions: 2, accept both string and list; 3, yes, warn; 5, nesting 3 or 4 and `use:` chains 5 (the real config has 8 of 147 profiles at depth 3); 6, full dotted names only, so they can be found with `grep`; 7, no, use a smaller helper profile.

## Decision

Pending.
