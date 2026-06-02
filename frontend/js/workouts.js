let plannedExercises = [];

document.addEventListener("DOMContentLoaded", async () => {
    await loadWorkouts();
    await loadExercises();
});

// Fetch all workouts (requires login)
async function loadWorkouts() {
    const res = await fetch('/api/workouts', { credentials: 'include' });
    const list = await res.json();

    const container = document.getElementById("workout-list");
    container.innerHTML = "";

    list.forEach(w => {
        const div = document.createElement("div");
        div.className = "workout-item";
        div.innerHTML = `
            <strong>${w.name}</strong>
            <button onclick="duplicateWorkout(${w.id})">Duplicate</button>
        `;
        container.appendChild(div);
    });
}

// Load exercises into dropdown
async function loadExercises() {
    const res = await fetch('/api/exercises');
    const list = await res.json();

    const sel = document.getElementById("exerciseSelect");
    sel.innerHTML = "";

    list.forEach(ex => {
        const opt = document.createElement("option");
        opt.value = ex.id;
        opt.textContent = ex.name;
        sel.appendChild(opt);
    });
}

// Add exercise to planned list
document.getElementById("addExercise").addEventListener("click", () => {
    const id = parseInt(document.getElementById("exerciseSelect").value);
    const sets = document.getElementById("sets").value.trim();
    const reps = document.getElementById("reps").value.trim();
    const weight = document.getElementById("weight").value.trim();
    const rest = document.getElementById("rest").value.trim();

    if (!id || !sets || !reps) {
        alert("Exercise, sets, and reps are required.");
        return;
    }

    // store user input AS-IS, normalized at submit time
    plannedExercises.push({
        exerciseID: id,
        sets,
        reps,
        weight,
        restTime: rest
    });

    renderPlanned();
    updateSummary();
});

// Render planned exercises
function renderPlanned() {
    const ul = document.getElementById("planned");
    ul.innerHTML = "";

    plannedExercises.forEach(ex => {
        const li = document.createElement("li");
        li.textContent =
            `Exercise ${ex.exerciseID}: ${ex.sets} sets x ${ex.reps} reps (weight ${ex.weight || 0}, rest ${ex.restTime || 0}s)`;
        ul.appendChild(li);
    });
}

// Update workout summary box
function updateSummary() {
    const sum = document.getElementById("summaryBox");
    sum.textContent = JSON.stringify(plannedExercises, null, 2);
}

// Save workout
document.getElementById("create-form").addEventListener("submit", async (e) => {
    e.preventDefault();

    const name = document.getElementById("wname").value.trim();

    if (!name) {
        alert("Workout name required.");
        return;
    }

    // Convert all numeric strings to actual numbers here
    const sanitizedExercises = plannedExercises.map(ex => ({
        exerciseID: Number(ex.exerciseID),
        sets: Number(ex.sets),
        reps: ex.reps,
        weight: Number(ex.weight),
        restTime: Number(ex.restTime)
    }));

    const payload = {
        name,
        exercises: sanitizedExercises
    };

    const res = await fetch('/api/workouts', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });

    const data = await res.json();

    if (!res.ok) {
        alert(data.error || "Failed to create workout.");
        return;
    }

    alert("Workout created.");
    plannedExercises = [];
    renderPlanned();
    updateSummary();
    await loadWorkouts();
});

// Duplicate workout
async function duplicateWorkout(id) {
    const res = await fetch(`/api/workouts/${id}/duplicate`, {
        method: 'POST',
        credentials: 'include'
    });

    if (!res.ok) {
        alert("Failed to duplicate workout.");
        return;
    }

    alert("Workout duplicated.");
    await loadWorkouts();
}
