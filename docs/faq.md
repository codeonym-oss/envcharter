# Questions

## Does my application need to change?

No. envcharter does not load env files. docker compose, your framework or your dotenv library reads them as before, and
sees the rules as comments.

## How is this different from an .env.example?

An `.env.example` lists the keys. It cannot say that a port must be a number, that two passwords must match, or how to
make a secret, and nothing notices when your `.env` falls behind. Add `# @env` lines to it, and it can.

## How is this different from varlock?

[varlock](https://github.com/dmno-dev/varlock) also describes env files with comments, in its own `@env-spec` format.
It loads the values into your program and can fetch them from secret managers. envcharter loads nothing: it checks and
completes the files other tools read. Choose varlock to *deliver* the values, and envcharter to keep *files* right.

## How is this different from checking in my code?

Libraries such as pydantic-settings or zod check one program's settings when it starts. That is worth having. envcharter
works before anything starts, in any language, and across the files of several services, where one program cannot look.

## Can I use it with a secret manager?

Yes, side by side. If your deployment writes env files from a manager, run `envcharter check` on them before you start
anything. Locally, use `generate` for throwaway secrets.

## Can I use it in production?

If you deploy with env files, yes. [`check --strict`](recipes/ci.md#before-a-deployment) before a start is made for it.
The format is a draft of version 1, and envcharter is before 1.0, so read the [changelog](changelog.md) when you update.

## Why is an unknown directive an error?

Because `min_len=32` would otherwise look like a rule and check nothing.

## Can someone else implement the format?

Please do. [The format](reference/format.md) is defined apart from the program, and the
[conformance cases](https://github.com/codeonym-oss/envcharter/tree/main/conformance) show what each rule must report.

## Where does the name come from?

A charter is a document that says what something may and must do. This one is for env files.
