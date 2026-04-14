#!/bin/bash
#
# Configures the JFrog Xray → Jira integration on the JFrog dev instance.
# Requires JF_URL, JF_USER, JF_PASSWORD, and Jira credentials to be set.
#
set -euo pipefail

: "${JF_URL:?Set JF_URL}"
: "${JF_USER:?Set JF_USER}"
: "${JF_PASSWORD:?Set JF_PASSWORD}"
: "${JIRA_URL:?Set JIRA_URL}"
: "${JIRA_USERNAME:?Set JIRA_USERNAME}"
: "${JIRA_API_TOKEN:?Set JIRA_API_TOKEN}"

echo "============================================"
echo " JFrog Xray → Jira Integration Setup"
echo " Target: ${JF_URL}"
echo " Jira  : ${JIRA_URL}"
echo "============================================"
echo ""

# ── 1. Create Jira integration (Basic Auth, Cloud) ──
echo "[1/4] Creating Jira integration (cloud, basic auth, skip_proxy=false) ..."

curl -s -u "${JF_USER}:${JF_PASSWORD}" \
    -X POST "${JF_URL}/api/v1/ticketing/jira-integrations" \
    -H "Content-Type: application/json" \
    -d '{
        "connection_name": "evasec-cloud",
        "auth_type": "basic",
        "username": "'"${JIRA_USERNAME}"'",
        "password": "'"${JIRA_API_TOKEN}"'",
        "installation_type": "cloud",
        "jira_server_url": "'"${JIRA_URL}"'",
        "skip_proxy": false
    }' | python3 -m json.tool 2>/dev/null || echo "(response above)"

echo ""

# ── 2. Create a second integration pointing to mock server (SSRF target) ──
echo "[2/4] Creating SSRF-test integration (server, skip_proxy=true) ..."
echo "       (Update MOCK_JIRA_URL to your actual mock server address)"

MOCK_JIRA_URL="${MOCK_JIRA_URL:-http://127.0.0.1:5000}"

curl -s -u "${JF_USER}:${JF_PASSWORD}" \
    -X POST "${JF_URL}/api/v1/ticketing/jira-integrations" \
    -H "Content-Type: application/json" \
    -d '{
        "connection_name": "ssrf-test-mock",
        "auth_type": "basic",
        "username": "test@test.com",
        "password": "anything",
        "installation_type": "server",
        "jira_server_url": "'"${MOCK_JIRA_URL}"'",
        "skip_proxy": true
    }' | python3 -m json.tool 2>/dev/null || echo "(response above)"

echo ""

# ── 3. List current integrations ──
echo "[3/4] Listing all Jira integrations ..."

curl -s -u "${JF_USER}:${JF_PASSWORD}" \
    -X GET "${JF_URL}/api/v1/ticketing/jira-integrations" \
    -H "Accept: application/json" | python3 -m json.tool 2>/dev/null || echo "(response above)"

echo ""

# ── 4. Test the legitimate integration ──
echo "[4/4] Testing connection to ${JIRA_URL} ..."

curl -s -u "${JF_USER}:${JF_PASSWORD}" \
    -X POST "${JF_URL}/api/v1/ticketing/jira-integrations/test" \
    -H "Content-Type: application/json" \
    -d '{
        "connection_name": "evasec-cloud",
        "auth_type": "basic",
        "username": "'"${JIRA_USERNAME}"'",
        "password": "'"${JIRA_API_TOKEN}"'",
        "installation_type": "cloud",
        "jira_server_url": "'"${JIRA_URL}"'",
        "skip_proxy": false
    }' | python3 -m json.tool 2>/dev/null || echo "(response above)"

echo ""
echo "[+] Integration setup complete."
echo "    Next steps:"
echo "    - Create a Profile in the Xray UI mapping to XSEC project"
echo "    - Create a Watch with the profile attached"
echo "    - Enable 'Create Jira Ticket' in a Policy rule"
