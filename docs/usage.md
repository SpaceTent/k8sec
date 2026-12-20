# Using k8sec

A walkthrough of the three things `k8sec` does: browse, edit and create Secrets. All the
output below is real output from `k8sec v0.0.2`. The screenshots were taken against a local
test API server with a few sample Secrets in a `demo` namespace.

## Before you start

```bash
kubectl config current-context        # k8sec uses this context from ~/.kube/config
kubectl auth can-i list secrets -n demo
kubectl auth can-i update secrets -n demo
kubectl auth can-i create secrets -n demo
```

Set your editor if you don't want `nano`:

```bash
export EDITOR=vim
```

## Browse

```bash
k8sec -n demo
```

![k8sec listing four Secrets in the demo namespace](images/k8sec-list.png)

Each entry shows the Secret name and its namespace. Move with `↑`/`↓` or `j`/`k`. Press
`q` or `Esc` to leave without doing anything; `k8sec` prints `No secret selected.`

## Filter

Press `/` and type part of a name. Matching is fuzzy, so `post` finds
`postgres-credentials`:

![Filtering with "post" leaves one match](images/k8sec-filter.png)

Press `Enter` to edit the top match straight away, or `Esc` to cancel the filter.

> Typing `a` while filtering switches to *add new Secret* mode (see
> [Limitations](../README.md#limitations)). Filter on other letters for now.

## Edit

Highlight a Secret and press `Enter`. Your editor opens a temporary file with one decoded
`KEY=VALUE` per line, sorted alphabetically:

```text
POSTGRES_DB=app
POSTGRES_PASSWORD=change-me
POSTGRES_USER=app
```

Change `POSTGRES_PASSWORD=change-me` to a new value, save and exit:

```text
Secret postgres-credentials updated.
```

Check it with kubectl:

```console
$ kubectl -n demo get secret postgres-credentials \
    -o go-template='{{range $k,$v := .data}}{{$k}}={{$v | base64decode}}{{"\n"}}{{end}}'
POSTGRES_DB=app
POSTGRES_PASSWORD=s3cure-n3w-pass
POSTGRES_USER=app
```

If you exit the editor without changing anything:

```text
no changes
```

### The edit file

To make larger Secrets easier to read, `k8sec` lays the file out like this:

- **Keys are sorted alphabetically**, whatever order they're stored in.
- **Related keys are grouped.** When two or more keys share a prefix (the text before the
  first `_`), they form a group, and a blank line separates each group from the entries
  around it. Keys with no underscore, or whose prefix no other key shares, sit together
  without blank lines between them.

For example, take an app's Secret with twenty keys, created in no particular order:

```text
STRIPE_WEBHOOK_SECRET=whsec_example
DATABASE_USER=app
PORT=8080
AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
LOG_LEVEL=info
SMTP_HOST=smtp.example.com
DATABASE_HOST=db.internal
STRIPE_API_KEY=sk_test_example
AWS_REGION=eu-west-1
SENTRY_DSN=https://abc123@o0.ingest.sentry.io/0
SMTP_PASSWORD=change-me
DATABASE_PASSWORD=change-me
REDIS_URL=redis://cache:6379
AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
SMTP_USER=mailer
DATABASE_NAME=app
DEBUG=false
SMTP_PORT=587
DATABASE_PORT=5432
JWT_SECRET=change-me-too
```

`k8sec` opens it as:

```text
AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
AWS_REGION=eu-west-1
AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY

DATABASE_HOST=db.internal
DATABASE_NAME=app
DATABASE_PASSWORD=change-me
DATABASE_PORT=5432
DATABASE_USER=app

DEBUG=false
JWT_SECRET=change-me-too
LOG_LEVEL=info
PORT=8080
REDIS_URL=redis://cache:6379
SENTRY_DSN=https://abc123@o0.ingest.sentry.io/0

SMTP_HOST=smtp.example.com
SMTP_PASSWORD=change-me
SMTP_PORT=587
SMTP_USER=mailer

STRIPE_API_KEY=sk_test_example
STRIPE_WEBHOOK_SECRET=whsec_example
```

`AWS_`, `DATABASE_`, `SMTP_` and `STRIPE_` each have two or more keys, so each gets its own
block. `DEBUG` and `PORT` have no underscore, and `JWT_`, `LOG_`, `REDIS_` and `SENTRY_`
are each used only once, so those six keys share one block in alphabetical order.

The ordering and blank lines are only for display. Kubernetes doesn't store an order, the
blank lines are ignored when the file is read back, and opening and saving without edits
still prints `no changes`. `--backup` files use the same layout.

### Comments that stay with the Secret

Lines starting with `#` are dropped when you save. To keep a note in the Secret, add it as
a key that starts with `_`: `_S3=bucket credentials for uploads` is a note about `S3` and
the `S3_` keys. `k8sec` puts it directly above the first key that is `S3` or starts with
`S3_`:

```text
_NOTES=owned by the platform team

_DATABASE=primary db, rotated quarterly
DATABASE_URL=postgres://db.internal/app

LOG_LEVEL=info
PORT=8080

_S3=bucket credentials for uploads
S3_BOB=muppet
S3_PASSWORD=change-me
S3_USER=mark
```

- A note can describe a group (`_S3`), a single key (`_DATABASE_URL`), or the prefix of a
  single key (`_DATABASE` above `DATABASE_URL`). A note on a key that isn't in a group gives
  that key its own block.
- Notes that match no key (`_NOTES` above) go at the top of the file.
- Notes are ordinary keys in the Secret. Edit or delete them like any other line.

> A note is visible to your app. A pod that loads the Secret with `envFrom` gets `_S3` as
> an environment variable, and a Secret mounted as a volume gets a file called `_S3`. Don't
> use notes in Secrets whose consumers reject unknown keys.

Rules for the file:

- One `KEY=VALUE` per line. Everything after the first `=` is the value.
- Blank lines, lines without `=`, and lines that start with `#` after optional whitespace are ignored.
- Delete or comment out a line to remove its key. Add a line to add a key.
- **Don't use `k8sec` on Secrets with multi-line values** (certificates, keys, JSON). They
  get truncated to their first line and written back even if you change nothing.

## Create

Press `a` in the list. `k8sec` leaves the TUI and asks for a name and namespace (press
`Enter` to accept the namespace in brackets):

```text
Enter secret name: must be lowercase alphanumeric, '-' or '_': webhook-tokens
Enter namespace [demo]:
```

Your editor opens an empty file. Add `KEY=VALUE` lines, for example:

```text
GITHUB_WEBHOOK_SECRET=whsec_example
```

Save and exit:

```text
Secret webhook-tokens created in namespace demo.
```

```console
$ kubectl -n demo get secret webhook-tokens
NAME             TYPE     DATA   AGE
webhook-tokens   Opaque   1      2s
```

Exiting with an empty file prints `no changes` and creates nothing. Kubernetes names may
only use lowercase letters, digits, `-` and `.`; despite the prompt, `_` is rejected by the
API.

## Choosing the namespace

`k8sec` picks the namespace in this order:

1. `-n <namespace>`
2. the `NAMESPACE` environment variable
3. `default`

The namespace on your kubeconfig context is **not** used. If you only have access to one
namespace, always pass `-n`. Otherwise you'll see an error like:

```text
panic: secrets is forbidden: User "system:serviceaccount:demo:k8sec-user" cannot list resource "secrets" in API group "" in the namespace "default"
```

## Troubleshooting

| Message | Cause | Fix |
| --- | --- | --- |
| `panic: stat /home/you/.kube/config: no such file or directory` | No kubeconfig at the default path | Create `~/.kube/config` or copy/symlink your kubeconfig there |
| `panic: ... is forbidden: ... cannot list resource "secrets"` | Missing RBAC or wrong namespace | Pass `-n`, or see [permissions.md](permissions.md) |
| `panic: exec: "nano": executable file not found in $PATH` | `EDITOR` unset and `nano` not installed | `export EDITOR=vim` (or install nano) |
| `panic: exec: "code --wait": executable file not found` | `EDITOR` contains arguments | Point `EDITOR` at a wrapper script |
