# FTP Honeypot in GO

Honeypot that simulates the start of a FTP connection. It denies all the access and register what every client tries.

## Characteristics

- Handles multiple connections at once
- Simulates the `USER`, `PASS`, and `QUIT` commands and always rejects the login.
- Closes connections after one minute of inactivity
- Logs events
- Summary of login attempts per user using the `stats` mode.

## How to use it

Start the server (it starts in port 2121):

```bash
go run .
```

From another terminal:

```bash
nc localhost 2121
```


```
220 Service ready for new user.
USER pepe
331 User name okay, need password.
PASS 1234
530 Not logged in.
QUIT
221 Service closing control connection.
```

To see stats:

```bash
go run . stats
```

## Warning

This is an educative project, its highly insecure in real situations, don't try to use as a real honeypot.
