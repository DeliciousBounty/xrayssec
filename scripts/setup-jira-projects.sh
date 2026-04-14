#!/bin/bash
#
# Creates the Jira projects, issue types, and custom fields needed for the
# pentest lab.  Requires JIRA_URL, JIRA_USERNAME, and JIRA_API_TOKEN to be
# set (source .env first).
#
set -euo pipefail

: "${JIRA_URL:?Set JIRA_URL}"
: "${JIRA_USERNAME:?Set JIRA_USERNAME}"
: "${JIRA_API_TOKEN:?Set JIRA_API_TOKEN}"

AUTH=$(printf '%s:%s' "$JIRA_USERNAME" "$JIRA_API_TOKEN" | base64)

jira_api() {
    local method=$1 path=$2; shift 2
    curl -s -X "$method" \
        "${JIRA_URL}/rest/api/3${path}" \
        -H "Authorization: Basic ${AUTH}" \
        -H "Content-Type: application/json" \
        -H "Accept: application/json" \
        "$@"
}

echo "[*] Creating project XSEC ..."
jira_api POST /project -d '{
    "key": "XSEC",
    "name": "Xray Security Testing",
    "projectTypeKey": "software",
    "leadAccountId": "'"$(jira_api GET /myself | python3 -c "import sys,json; print(json.load(sys.stdin)['accountId'])")"'",
    "description": "Primary pentest target project for Xray-Jira integration"
}' | python3 -m json.tool || echo "  (may already exist)"

echo "[*] Creating project PRIV ..."
jira_api POST /project -d '{
    "key": "PRIV",
    "name": "Private Restricted Project",
    "projectTypeKey": "software",
    "leadAccountId": "'"$(jira_api GET /myself | python3 -c "import sys,json; print(json.load(sys.stdin)['accountId'])")"'",
    "description": "Restricted project for cross-project BAC testing"
}' | python3 -m json.tool || echo "  (may already exist)"

echo "[*] Creating project INJT ..."
jira_api POST /project -d '{
    "key": "INJT",
    "name": "Injection Test Project",
    "projectTypeKey": "software",
    "leadAccountId": "'"$(jira_api GET /myself | python3 -c "import sys,json; print(json.load(sys.stdin)['accountId'])")"'",
    "description": "Custom-fields project for input validation and injection testing"
}' | python3 -m json.tool || echo "  (may already exist)"

echo ""
echo "[*] Creating custom fields ..."

for field_spec in \
    '{"name":"Severity","type":"com.atlassian.jira.plugin.system.customfieldtypes:select","searcherKey":"com.atlassian.jira.plugin.system.customfieldtypes:multiselectsearcher"}' \
    '{"name":"VulnID","type":"com.atlassian.jira.plugin.system.customfieldtypes:textfield","searcherKey":"com.atlassian.jira.plugin.system.customfieldtypes:textsearcher"}' \
    '{"name":"ArtifactPath","type":"com.atlassian.jira.plugin.system.customfieldtypes:textfield","searcherKey":"com.atlassian.jira.plugin.system.customfieldtypes:textsearcher"}' \
    '{"name":"CustomScore","type":"com.atlassian.jira.plugin.system.customfieldtypes:float","searcherKey":"com.atlassian.jira.plugin.system.customfieldtypes:exactnumber"}' \
    '{"name":"Component","type":"com.atlassian.jira.plugin.system.customfieldtypes:textfield","searcherKey":"com.atlassian.jira.plugin.system.customfieldtypes:textsearcher"}'
do
    name=$(echo "$field_spec" | python3 -c "import sys,json; print(json.load(sys.stdin)['name'])")
    echo "  -> ${name}"
    jira_api POST /field -d "$field_spec" || echo "     (may already exist)"
done

echo ""
echo "[*] Creating sample issues in XSEC for ticket-flow testing ..."

for i in 1 2 3; do
    jira_api POST /issue -d '{
        "fields": {
            "project": {"key": "XSEC"},
            "summary": "XSEC-'"$i"' Security test ticket",
            "issuetype": {"name": "Task"},
            "description": {
                "type": "doc",
                "version": 1,
                "content": [{"type": "paragraph", "content": [{"type": "text", "text": "Auto-created for pentest lab integration testing."}]}]
            }
        }
    }' | python3 -c "import sys,json; d=json.load(sys.stdin); print(f'  Created: {d.get(\"key\",\"?\")}')" 2>/dev/null || echo "  (issue $i failed)"
done

echo ""
echo "[+] Jira lab setup complete."
echo "    Projects: XSEC, PRIV, INJT"
echo "    Custom fields: Severity, VulnID, ArtifactPath, CustomScore, Component"
echo "    Sample issues created in XSEC"
