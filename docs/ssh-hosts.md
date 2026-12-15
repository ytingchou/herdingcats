# SSH remote hosts

HerdingCats reuses your existing OpenSSH configuration and keys. It stores
only the host alias/name and declared capabilities — never credentials,
private keys, or passwords. Host-key verification is preserved.

```sh
herdingcats host add linux-vm my-linux-alias --capabilities git,python,java,maven
herdingcats host list
herdingcats host doctor linux-vm   # ssh -G resolve + BatchMode probe (herdr/pi/git presence)
herdingcats host remove linux-vm
```

`host add` resolves the alias with `ssh -G`; `host doctor` is the only
command that connects (BatchMode, 10s timeout, no password prompt).
Bots declare `requiredCapabilities`; your personal host mapping decides
which SSH host satisfies them — shared Bot templates never contain your
hostnames or usernames.

v0.1 scope: host management + capability probing + SSH command
construction. Remote worker lifecycle with disconnect/reconnect
reconciliation is the next milestone (see `.agent/STATUS.md`); HerdingCats
does not pretend remote execution works before it is live-validated, and
never installs software on remote hosts silently. No extra network ports:
transport is SSH stdio/tunneling. SQLite/state files are never shared over
SSH or network filesystems — one controller database per machine.
