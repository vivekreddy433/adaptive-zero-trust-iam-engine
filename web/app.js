const API_BASE = "http://localhost:8080";

let token = "";

async function login() {
    const email = document.getElementById("loginEmail").value;
    const password = document.getElementById("loginPassword").value;

    const response = await fetch(`${API_BASE}/login`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
        },
        body: JSON.stringify({
            email,
            password,
        }),
    });

    const data = await response.json();

    if (data.token) {
        token = data.token;
    }

    document.getElementById("output").textContent =
        JSON.stringify(data, null, 2);
}

async function getProfile() {
    const response = await fetch(`${API_BASE}/profile`, {
        headers: {
            Authorization: `Bearer ${token}`,
        },
    });

    const data = await response.json();

    document.getElementById("output").textContent =
        JSON.stringify(data, null, 2);
}

async function getAdminDashboard() {
    const response = await fetch(`${API_BASE}/admin/dashboard`, {
        headers: {
            Authorization: `Bearer ${token}`,
        },
    });

    const data = await response.json();

    document.getElementById("output").textContent =
        JSON.stringify(data, null, 2);
}

async function getAuditLogs() {
    const response = await fetch(`${API_BASE}/audit/logs`, {
        headers: {
            Authorization: `Bearer ${token}`,
        },
    });

    const data = await response.json();

    document.getElementById("output").textContent =
        JSON.stringify(data, null, 2);
}
async function evaluateRisk() {
    const user_id = document.getElementById("riskUserId").value;
    const location = document.getElementById("riskLocation").value;
    const failed_attempts = parseInt(
        document.getElementById("riskFailedAttempts").value
    );

    const device_trusted =
        document.getElementById("riskTrustedDevice").checked;

    const resource = document.getElementById("riskResource").value;

    const response = await fetch(`${API_BASE}/access/decision`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
            user_id,
            location,
            failed_attempts,
            device_trusted,
            resource,
        }),
    });

    const data = await response.json();

    document.getElementById("output").textContent =
        JSON.stringify(data, null, 2);
}