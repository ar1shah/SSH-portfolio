# ssh-portfolio

A terminal portfolio served over SSH. No browser needed.

```
ssh ssh.ar13.dev -p 2222
```

---

## Local dev

**Prerequisites:** Go 1.22+

**Windows — if `go` is not recognized**, add Go to your user PATH (`C:\Program Files\Go\bin`) or run this once per PowerShell session:

```powershell
$env:Path += ";C:\Program Files\Go\bin"
```

```bash
cd ssh-portfolio
go run .
```

Connect from another terminal:

```bash
ssh -p 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null localhost
```

**Windows (PowerShell):**

```powershell
ssh -p 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=NUL localhost
```

The host key is written to `.ssh/ssh_portfolio_host_key` on first run. It's gitignored.

---

## Editing your content

Placeholder content is at the top of [`tui/home.go`](tui/home.go).

## Updating the portrait

```bash
go install github.com/TheZoraiz/ascii-image-converter@latest
ascii-image-converter portrait.jpg -C -W 40
```

Paste the output into [`assets/portrait.go`](assets/portrait.go).

---

## Deploying to a VPS

See [`deploy/ssh-portfolio.service`](deploy/ssh-portfolio.service) and [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml).

GitHub Actions secrets: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`
