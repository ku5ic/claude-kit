# vps-provisioning sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- https://certbot.eff.org/
- https://nginx.org/en/docs/
- https://wiki.debian.org/UnattendedUpgrades
- https://manpages.ubuntu.com/manpages/noble/man8/ufw.8.html

### Version notes

Checked: 2026-12-02 against https://ubuntu.com/about/release-cycle, https://www.debian.org/releases/, https://nginx.org/en/CHANGES, https://eff-certbot.readthedocs.io/en/latest/using.html, https://github.com/mvo5/unattended-upgrades and https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Referrer-Policy

- 2026-12-02: Debian 13.8, Ubuntu 26.04 and 24.04 LTS, nginx 1.31.10 mainline and 1.30.8 stable, certbot 5.10.0. `Referrer-Policy` moved to `strict-origin-when-cross-origin`, the browser default per MDN. nginx 1.29.7 made `proxy_http_version 1.1` and the empty `Connection` header defaults. `certbot revoke` asks before deleting. unattended-upgrades uses `MailReport` over `MailOnlyOnError`.

Check distribution LTS support windows before provisioning.

- Debian 13 (2025-08-09) and Ubuntu 26.04 LTS (2026-04-23): the new baseline. Corrected `Restart=always` (a `systemctl stop` is never restarted) and the fail2ban `sshd` backend on Debian.
- Ubuntu 24.04 LTS support ends May 2029 (standard), May 2034 (ESM), May 2039 (Legacy add-on). Corrected from April.
  Older guidance removed 2026-12-02; see git history.
- Certbot version and plugin names change; verify `certbot --version` and available plugins.

### Left to linters

Checked: 2026-11-11. No default check in the kit's set (go vet and golangci-lint defaults, ruff defaults, ESLint `js.configs.recommended`, shellcheck with no flags, `tsc --strict`) reads `sshd_config`, ufw rules, nginx or systemd configs, sudoers, or certbot and fail2ban setup, so no rule was dropped. The shell commands here are examples, and no rule is a shell-script rule shellcheck reports, so nothing was probed. `nginx -t`, `systemd-analyze verify`, `visudo`, ansible-lint, and certbot's own checks aren't in that set and don't count.

## reference/firewall.md

### References

- https://manpages.ubuntu.com/manpages/noble/man8/ufw.8.html

## reference/hardening.md

### References

- https://wiki.debian.org/UnattendedUpgrades
- https://help.ubuntu.com/community/AutomaticSecurityUpdates
- https://www.fail2ban.org/wiki/index.php/MANUAL_0_8

## reference/nginx.md

### References

- https://nginx.org/en/docs/http/ngx_http_proxy_module.html
- https://nginx.org/en/docs/http/ngx_http_core_module.html

## reference/ssl-tls.md

### References

- https://eff-certbot.readthedocs.io/using.html
- https://letsencrypt.org/docs/

## reference/systemd.md

### References

- https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html
