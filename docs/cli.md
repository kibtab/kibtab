# The Kibtab Command

Version 1.0.0. This document holds the command line interface of Kibtab.
The interface is frozen at v1.0.0.

Read [the configuration guide](self-hosting/configuration.md) for each
setting.
Read [the install guide](install.md) to put the binary on the `PATH`.
Read [the REST interface definition](openapi.yaml) for each route.

## The Command

Kibtab holds one command. The command starts the instance.

```bash
kibtab
```

## The Flags

The v1.0.0 command holds no flag. It reads no argument.
Each setting comes from the environment.
Read [the configuration guide](self-hosting/configuration.md) for each
variable.

The command exits with code `1` when it receives an argument.
It writes one line to standard error and it starts no instance.
Remove the argument before you start the instance.

## The Exit Codes

| Code | Meaning |
| --- | --- |
| `0` | The serve call ended with no error. |
| `1` | The instance failed to start. The serve call failed. |

Kibtab writes the reason to standard error before it exits with `1`.
Read [the runbook](runbook.md) when the instance exits at start.

## Next Steps

* Read [the configuration guide](self-hosting/configuration.md) for each setting.
* Read [the runbook](runbook.md) for the first start and for a fault.
* Read [the REST interface definition](openapi.yaml) for each route.
