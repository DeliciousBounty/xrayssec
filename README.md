# XraySec — JFrog Xray ↔ Jira Integration Pentest Lab

Security testing lab for the JFrog Xray → Jira ticketing integration.
Based on [jfrog/Evidence-Examples/jira](https://github.com/jfrog/Evidence-Examples/tree/main/examples/jira), adapted for penetration testing.

## Credentials & Endpoints

| Resource | URL / Value |
|---|---|
| **Jira Cloud** | https://evasec.atlassian.net |
| **Jira API Token** | *(stored in `.env` and GitHub Secrets — do NOT commit)* |
| **JFrog Xray** | https://z0evatestjira.jfrogdev.org |
| **JFrog User** | `admin` / *(see `.env`)* |
| **GitHub Repo** | https://github.com/DeliciousBounty/xrayssec |
| **GitHub PAT** | *(stored in `.env` and GitHub Secrets — do NOT commit)* |

> **Rotate all tokens after testing.**

## Repository Structure

```
xrayssec/
├── .env                                    # All credentials in one place
├── .github/workflows/
│   └── xray-jira-integration.yml           # GitHub Actions CI/CD pipeline
├── Dockerfile                              # Mock Jira + sample app container
├── app/
│   ├── server.py                           # Mock Jira REST API (Flask)
│   └── requirements.txt
├── helper/
│   ├── main.go                             # JIRA evidence tool (from Evidence-Examples)
│   ├── jira.go                             # Jira client + markdown generator
│   ├── build.sh                            # Build script
│   ├── go.mod / go.sum                     # Go dependencies
├── scripts/
│   ├── setup-jira-projects.sh              # Auto-create XSEC/PRIV/INJT projects
│   ├── setup-xray-integration.sh           # Configure Xray → Jira integration
│   ├── test-ssrf-vectors.sh                # 18 SSRF payload tests
│   ├── test-header-injection.sh            # 9 header injection tests
│   └── test-bac.sh                         # Broken access control probes
└── README.md
```

## How the Integration Works

```
┌─────────────┐     ┌──────────┐     ┌─────────────────┐     ┌──────────────┐
│  Xray Watch  │────▶│  Policy   │────▶│  Jira Profile    │────▶│  Jira Ticket  │
│  (repos/     │     │  (rules + │     │  (project +      │     │  (created in  │
│   builds)    │     │  actions) │     │   issue type +   │     │   Jira board) │
└─────────────┘     └──────────┘     │   field mapping) │     └──────────────┘
                                      └─────────────────┘
```

1. **Watch** monitors repositories/builds for vulnerabilities
2. **Policy** defines rules; when matched, triggers "Create Jira Ticket"
3. **Profile** maps violation data → Jira project, issue type, custom fields (via macros)
4. **Xray sends HTTP POST** to `jira_server_url` with credentials to create the ticket

**Attack surface**: The `jira_server_url` field + custom headers + `skip_proxy` toggle.

## Quick Start

### 1. Set up Jira projects

```bash
source .env
bash scripts/setup-jira-projects.sh
```

Creates 3 projects:
- **XSEC** — main target (receives vulnerability tickets)
- **PRIV** — restricted (for cross-project access control testing)
- **INJT** — custom fields project (for injection testing)

### 2. Configure Xray → Jira integration

```bash
source .env
bash scripts/setup-xray-integration.sh
```

Creates two integrations on the JFrog instance:
- `evasec-cloud` — legitimate integration to your Jira
- `ssrf-test-mock` — points to mock server for SSRF testing

### 3. Run the mock Jira server (for SSRF capture)

```bash
docker build -t mock-jira .
docker run -p 5000:5000 mock-jira
```

All requests Xray sends are logged. View captured requests:

```bash
curl http://localhost:5000/_logs | python3 -m json.tool
```

### 4. Run pentest scripts

```bash
source .env
bash scripts/test-ssrf-vectors.sh          # SSRF probes
bash scripts/test-header-injection.sh       # Header injection
bash scripts/test-bac.sh                    # Broken access control
```

## Pentest Checklist

### Phase 0 — Lab Setup
- [ ] Update `.env` with correct Jira email (JIRA_USERNAME)
- [ ] Run `setup-jira-projects.sh` to create XSEC/PRIV/INJT
- [ ] Run `setup-xray-integration.sh` to link Xray → Jira
- [ ] Create a Profile in Xray UI → map to XSEC project, Bug issue type
- [ ] Create a Watch with test repo + attach profile
- [ ] Enable "Create Jira Ticket" in Policy rule
- [ ] Verify baseline ticket creation works

### Phase 1 — SSRF (CRITICAL)
- [ ] Run `test-ssrf-vectors.sh` — check for non-400/403 responses
- [ ] Point `jira_server_url` to mock server, inspect captured traffic
- [ ] Test cloud metadata: `http://169.254.169.254`
- [ ] Test DNS rebinding with custom domain
- [ ] Test protocol handlers: `file://`, `gopher://`, `dict://`
- [ ] Analyze timing differences for blind SSRF detection

### Phase 2 — Custom Headers (HIGH)
- [ ] Run `test-header-injection.sh`
- [ ] Try `custom_headers` field via REST API (hidden in SaaS UI)
- [ ] Test Host/X-Forwarded-For/Transfer-Encoding injection
- [ ] Test CRLF injection in header values
- [ ] Chain: headers → SSRF → internal endpoint

### Phase 3 — Broken Access Control (HIGH)
- [ ] Run `test-bac.sh`
- [ ] Create viewer user, test CRUD on integrations
- [ ] Cross-project access: user on XSEC tries PRIV
- [ ] API vs UI: test all blocked-in-UI actions via REST
- [ ] Path traversal in integration names / API paths

### Phase 4 — Proxy Bypass
- [ ] Toggle `skip_proxy: true` on SaaS (should be self-hosted only)
- [ ] Combine skip_proxy + internal URLs
- [ ] Test proxy header manipulation

### Phase 5 — Input Validation
- [ ] Oversized field values (10K+ chars)
- [ ] Special chars: `'`, `"`, `<>`, `${{}}`, `%00`, CRLF
- [ ] XSS via artifact names flowing into Jira tickets
- [ ] Template injection in macro-mapped fields
- [ ] Label injection (spaces → underscores, but what about other chars?)

### Phase 6 — Chaining
- [ ] Custom headers → SSRF → data exfiltration via ticket fields
- [ ] BAC → profile tampering → ticket hijacking
- [ ] Proxy bypass → internal SSRF → cloud metadata

## API Reference

### Xray Jira Integration API

| Method | Endpoint | Action |
|---|---|---|
| POST | `/api/v1/ticketing/jira-integrations` | Create integration |
| GET | `/api/v1/ticketing/jira-integrations` | List integrations |
| PUT | `/api/v1/ticketing/jira-integrations/{name}` | Update integration |
| DELETE | `/api/v1/ticketing/jira-integrations/{name}` | Delete integration |
| POST | `/api/v1/ticketing/jira-integrations/test` | Test connection |

### Jira Cloud REST API (v3)

| Method | Endpoint | Action |
|---|---|---|
| GET | `/rest/api/3/myself` | Verify authentication |
| GET | `/rest/api/3/project` | List projects |
| POST | `/rest/api/3/project` | Create project |
| POST | `/rest/api/3/issue` | Create issue |
| GET | `/rest/api/3/field` | List fields |
| POST | `/rest/api/3/field` | Create custom field |

## Documentation Links

- [JFrog Jira Integration Docs](https://docs.jfrog.com/security/docs/jira-integration)
- [JFrog Jira REST API](https://docs.jfrog.com/security/reference/create-jira-integration)
- [Jira Cloud REST API v3](https://developer.atlassian.com/cloud/jira/platform/rest/v3/)
- [JFrog Evidence-Examples (source)](https://github.com/jfrog/Evidence-Examples/tree/main/examples/jira)
