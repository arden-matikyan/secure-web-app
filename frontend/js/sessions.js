document.addEventListener("DOMContentLoaded", async () => {
    await loadSessions();
    await loadWorkoutsForStart();
});

// Fetch sessions
async function loadSessions() {
    const res = await fetch('/api/sessions', { credentials: 'include' });
    const list = await res.json();

    const container = document.getElementById("session-list");
    container.innerHTML = "";

    list.forEach(s => {
        const div = document.createElement("div");
        div.className = "session-item";
        div.innerHTML = `
            <strong>${s.workoutTemplate.name}</strong>
            <br>Started: ${s.startedAt}
            <br>Status: ${s.status}
            <button onclick="viewSession(${s.id})">View</button>
            ${s.status === "in_progress" ? `<button onclick="completeSession(${s.id})">Complete</button>` : ""}
        `;
        container.appendChild(div);
    });
}

// Load workouts into dropdown
async function loadWorkoutsForStart() {
    const res = await fetch('/api/workouts', { credentials: 'include' });
    const list = await res.json();

    const sel = document.getElementById("workoutSelect");
    sel.innerHTML = "";

    list.forEach(w => {
        const opt = document.createElement("option");
        opt.value = w.id;
        opt.textContent = w.name;
        sel.appendChild(opt);
    });
}

// Start session
document.getElementById("start-form").addEventListener("submit", async (e) => {
    e.preventDefault();

    const workoutTemplateID = parseInt(document.getElementById("workoutSelect").value);

    const res = await fetch('/api/sessions/start', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ workoutTemplateID })
    });

    if (!res.ok) {
        const data = await res.json();
        alert(data.error || "Failed to start session.");
        return;
    }

    alert("Session started.");
    await loadSessions();
});

// View session details
async function viewSession(id) {
    const res = await fetch(`/api/sessions/${id}`, { credentials: 'include' });
    const data = await res.json();

    const details = document.getElementById("session-details");

    details.innerHTML = `
        <h3>${data.workoutTemplate.name}</h3>
        Status: ${data.status}<br><br>
    `;

    data.entries.forEach(e => {
        const div = document.createElement("div");
        div.className = "entry-item";
        div.innerHTML = `
            <strong>${e.exercise.name}</strong><br>
            Sets: ${e.sets}<br>
            Reps: ${e.reps}<br>
            Weight: ${e.weight}<br>
            Notes: ${e.notes || "(none)"}<br>
            Completed: ${e.completed}<br>
            <button onclick="modifyEntry(${data.id}, ${e.id}, '${e.reps}', ${e.weight}, ${e.completed})">Edit Notes</button>
            <hr>
        `;
        details.appendChild(div);
    });
}

// Modify session entry — FIXED to send ALL fields
async function modifyEntry(sessionId, entryId, prevReps, prevWeight, prevCompleted) {
    const notes = prompt("Enter new notes (leave blank to keep current):");

    const payload = {
        notes: notes || null,
        reps: prevReps || null,
        weight: prevWeight || null,
        completed: prevCompleted ?? null
    };

    const res = await fetch(`/api/sessions/${sessionId}/entries/${entryId}`, {
        method: 'PATCH',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });

    const data = await res.json();

    if (!res.ok) {
        alert(data.error || "Update failed.");
        return;
    }

    alert("Entry updated");
    await viewSession(sessionId);
}

// Complete session
async function completeSession(id) {
    const res = await fetch(`/api/sessions/${id}/complete`, {
        method: 'POST',
        credentials: 'include'
    });

    if (!res.ok) {
        const data = await res.json();
        alert(data.error || "Failed to complete session.");
        return;
    }

    alert("Session completed.");
    await loadSessions();
}
