# Values that change on the way

An env file looks simple, but docker compose, shells and dotenv libraries do not agree on how to read one. The program
then receives something other than what the file says, and nobody is told.

```env
DB_PASSWORD=pa$HOME
```

docker compose replaces `$HOME`, so the container receives `pa/home/you`. The login fails, and the file looks right.

## What envcharter reports

Each of these is an `E-PARSE` error:

| You wrote | What goes wrong | Write instead |
|---|---|---|
| `A=pa$HOME` | docker compose replaces it from the shell | `A='pa$HOME'` |
| `A="pa${HOME}"` | The same: double quotes do not protect it | `A='pa${HOME}'` |
| `A=value # note` | The value ends at ` #` for some readers | Move the note to its own line |
| `A=#fff` | Some readers see a comment | `A='#fff'` |
| `A="a\nb"` | docker compose reads an escape | `A='a\nb'` |
| `A="a"b` | docker compose drops the `b` | `A=ab` |
| `A="a` | docker compose refuses the file, or reads on into the next lines | Close the quote |

`$$` is accepted: it is how docker compose spells a literal `$`.

## The short rule

**Letters, digits and `- . _ ~ : / @`** need no quotes. For anything else, use **single quotes**.

envcharter follows this rule for every value it writes. The secrets it generates never need quotes.

A value that contains a single quote or a line break cannot be written so that every reader agrees. Encode it first, for
example a private key as base64.

## Values over several lines

They are not supported: a value stays on one line. When a quote is not closed, envcharter reports `E-PARSE` and does not
read the lines after it as keys, because they may be the rest of a private key.
