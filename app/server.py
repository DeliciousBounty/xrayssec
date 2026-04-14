"""
Mock Jira Server for SSRF / Integration Testing.

This server mimics a subset of the Jira Cloud REST API so that JFrog Xray's
Jira integration can be pointed at it instead of a real Jira instance.

Every inbound request is logged (headers, body, query params) to help
identify what data Xray sends, which headers it includes, and whether
SSRF payloads or injected fields make it through.
"""

import json
import os
import sys
import time
from datetime import datetime
from flask import Flask, request, jsonify

app = Flask(__name__)

REQUEST_LOG = []


def log_request(tag=""):
    entry = {
        "timestamp": datetime.utcnow().isoformat() + "Z",
        "tag": tag,
        "method": request.method,
        "url": request.url,
        "path": request.path,
        "headers": dict(request.headers),
        "query": dict(request.args),
        "body": request.get_data(as_text=True),
        "remote_addr": request.remote_addr,
    }
    REQUEST_LOG.append(entry)
    print(json.dumps(entry, indent=2), file=sys.stderr, flush=True)
    return entry


# ---------- Jira REST API stubs ----------

PROJECT_KEY = os.environ.get("JIRA_PROJECT_KEY", "XSEC")

FAKE_PROJECTS = [
    {"id": "10000", "key": PROJECT_KEY, "name": "Xray Security Testing",
     "projectTypeKey": "software"},
    {"id": "10001", "key": "PRIV", "name": "Private Project",
     "projectTypeKey": "software"},
    {"id": "10002", "key": "INJT", "name": "Injection Test",
     "projectTypeKey": "software"},
]

FAKE_ISSUE_TYPES = [
    {"id": "10001", "name": "Bug", "subtask": False},
    {"id": "10002", "name": "Task", "subtask": False},
    {"id": "10003", "name": "Security", "subtask": False},
]

ISSUE_COUNTER = {"value": 1}


@app.route("/rest/api/2/serverInfo", methods=["GET"])
@app.route("/rest/api/3/serverInfo", methods=["GET"])
def server_info():
    log_request("serverInfo")
    return jsonify({
        "baseUrl": request.host_url.rstrip("/"),
        "version": "9.4.0",
        "versionNumbers": [9, 4, 0],
        "deploymentType": "Cloud",
        "buildNumber": 100000,
        "serverTitle": "XSEC Pentest Jira (mock)",
    })


@app.route("/rest/api/2/project", methods=["GET"])
@app.route("/rest/api/3/project", methods=["GET"])
def list_projects():
    log_request("listProjects")
    return jsonify(FAKE_PROJECTS)


@app.route("/rest/api/2/project/<key>", methods=["GET"])
@app.route("/rest/api/3/project/<key>", methods=["GET"])
def get_project(key):
    log_request(f"getProject:{key}")
    for p in FAKE_PROJECTS:
        if p["key"] == key:
            return jsonify(p)
    return jsonify({"errorMessages": [f"No project with key '{key}'"]}), 404


@app.route("/rest/api/2/issue/createmeta", methods=["GET"])
@app.route("/rest/api/3/issue/createmeta", methods=["GET"])
def create_meta():
    log_request("createMeta")
    return jsonify({
        "projects": [{
            **FAKE_PROJECTS[0],
            "issuetypes": FAKE_ISSUE_TYPES,
        }]
    })


@app.route("/rest/api/2/issue/createmeta/<project_key>/issuetypes", methods=["GET"])
@app.route("/rest/api/3/issue/createmeta/<project_key>/issuetypes", methods=["GET"])
def issue_types_for_project(project_key):
    log_request(f"issueTypes:{project_key}")
    return jsonify({"issueTypes": FAKE_ISSUE_TYPES})


@app.route("/rest/api/2/issuetype", methods=["GET"])
@app.route("/rest/api/3/issuetype", methods=["GET"])
def list_issue_types():
    log_request("listIssueTypes")
    return jsonify(FAKE_ISSUE_TYPES)


@app.route("/rest/api/2/issue", methods=["POST"])
@app.route("/rest/api/3/issue", methods=["POST"])
def create_issue():
    entry = log_request("createIssue")
    num = ISSUE_COUNTER["value"]
    ISSUE_COUNTER["value"] += 1
    issue_key = f"{PROJECT_KEY}-{num}"
    return jsonify({
        "id": str(10000 + num),
        "key": issue_key,
        "self": f"{request.host_url}rest/api/3/issue/{issue_key}",
    }), 201


@app.route("/rest/api/2/issue/<issue_key>", methods=["GET"])
@app.route("/rest/api/3/issue/<issue_key>", methods=["GET"])
def get_issue(issue_key):
    log_request(f"getIssue:{issue_key}")
    return jsonify({
        "id": "10001",
        "key": issue_key,
        "fields": {
            "summary": f"Mock issue {issue_key}",
            "status": {"name": "Open"},
            "issuetype": {"name": "Bug"},
            "project": {"key": issue_key.split("-")[0]},
            "priority": {"name": "High"},
        }
    })


@app.route("/rest/api/2/field", methods=["GET"])
@app.route("/rest/api/3/field", methods=["GET"])
def list_fields():
    log_request("listFields")
    return jsonify([
        {"id": "summary", "name": "Summary", "schema": {"type": "string"}},
        {"id": "description", "name": "Description", "schema": {"type": "string"}},
        {"id": "issuetype", "name": "Issue Type", "schema": {"type": "issuetype"}},
        {"id": "priority", "name": "Priority", "schema": {"type": "priority"}},
        {"id": "labels", "name": "Labels", "schema": {"type": "array", "items": "string"}},
        {"id": "customfield_10001", "name": "Severity", "schema": {"type": "string"}},
        {"id": "customfield_10002", "name": "VulnID", "schema": {"type": "string"}},
        {"id": "customfield_10003", "name": "ArtifactPath", "schema": {"type": "string"}},
        {"id": "customfield_10004", "name": "CustomScore", "schema": {"type": "number"}},
    ])


# ---------- Catch-all for undocumented calls ----------

@app.route("/", defaults={"path": ""}, methods=["GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"])
@app.route("/<path:path>", methods=["GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"])
def catch_all(path):
    log_request(f"catch_all:/{path}")
    return jsonify({"captured_path": f"/{path}", "note": "logged for analysis"}), 200


# ---------- Utility endpoints ----------

@app.route("/_logs", methods=["GET"])
def get_logs():
    """Retrieve all captured request logs."""
    return jsonify(REQUEST_LOG)


@app.route("/_logs/clear", methods=["POST"])
def clear_logs():
    """Clear all captured request logs."""
    REQUEST_LOG.clear()
    return jsonify({"status": "cleared"})


if __name__ == "__main__":
    port = int(os.environ.get("PORT", 5000))
    print(f"[*] Mock Jira server starting on port {port}", flush=True)
    app.run(host="0.0.0.0", port=port, debug=True)
