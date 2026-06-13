const state = {
  token: localStorage.getItem("fittrack_token") || "",
  latestWorkoutId: null,
  stats: { workout_count: 0, total_volume: 0, completed_sets: 0 },
};

const $ = (selector) => document.querySelector(selector);

function apiBase() {
  return $("#apiBase").value.trim().replace(/\/$/, "");
}

function headers(json = true) {
  const result = {};
  if (json) result["Content-Type"] = "application/json";
  if (state.token) result.Authorization = `Bearer ${state.token}`;
  return result;
}

function log(payload) {
  $("#apiLog").textContent = JSON.stringify(payload, null, 2);
}

function updateSession() {
  const dot = $("#authDot");
  if (state.token) {
    dot.classList.add("ok");
    $("#sessionState").textContent = "Авторизован";
    $("#tokenPreview").textContent = `${state.token.slice(0, 22)}...`;
  } else {
    dot.classList.remove("ok");
    $("#sessionState").textContent = "Не авторизован";
    $("#tokenPreview").textContent = "JWT отсутствует";
  }
}

async function request(path, options = {}) {
  let response;
  try {
    response = await fetch(`${apiBase()}${path}`, options);
  } catch (error) {
    throw new Error(`API Gateway is unavailable at "${apiBase() || "same-origin"}". Check that backend is running and /health is reachable.`);
  }
  const text = await response.text();
  let data = {};
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { error: text.trim() || `HTTP ${response.status}` };
    }
  }
  log({ status: response.status, data });
  if (!response.ok) {
    throw new Error(data.error || `HTTP ${response.status}`);
  }
  return data;
}

function formData(form) {
  return Object.fromEntries(new FormData(form).entries());
}

function asList(value) {
  return value
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

async function authenticate(path, form) {
  const data = await request(path, {
    method: "POST",
    headers: headers(),
    body: JSON.stringify(formData(form)),
  });
  state.token = data.access_token || "";
  localStorage.setItem("fittrack_token", state.token);
  updateSession();
}

async function loadExercises() {
  const params = new URLSearchParams();
  if ($("#muscleFilter").value) params.set("muscle_group", $("#muscleFilter").value);
  if ($("#equipmentFilter").value) params.set("equipment", $("#equipmentFilter").value);
  const data = await request(`/api/v1/exercises?${params.toString()}`, { headers: headers(false) });
  $("#exerciseRows").innerHTML = data
    .map(
      (item) => `
        <tr>
          <td>${item.id}</td>
          <td>${item.name}</td>
          <td>${item.muscle_group}</td>
          <td>${item.equipment}</td>
          <td>${item.difficulty}</td>
          <td>${item.technique}</td>
        </tr>
      `,
    )
    .join("");
}

async function saveProfile(event) {
  event.preventDefault();
  const data = formData(event.target);
  const payload = {
    name: data.name,
    age: Number(data.age),
    height_cm: Number(data.height_cm),
    weight_kg: Number(data.weight_kg),
    goal: data.goal,
    level: data.level,
    equipment: asList(data.equipment),
    limitations: asList(data.limitations),
  };
  await request("/api/v1/profiles/me", {
    method: "PUT",
    headers: headers(),
    body: JSON.stringify(payload),
  });
}

async function loadProfile() {
  const profile = await request("/api/v1/profiles/me", { headers: headers(false) });
  const form = $("#profileForm");
  form.elements.name.value = profile.name || "";
  form.elements.age.value = profile.age || "";
  form.elements.height_cm.value = profile.height_cm || "";
  form.elements.weight_kg.value = profile.weight_kg || "";
  form.elements.goal.value = profile.goal || "";
  form.elements.level.value = profile.level || "";
  form.elements.equipment.value = (profile.equipment || []).join(",");
  form.elements.limitations.value = (profile.limitations || []).join(",");
}

async function createWorkout(event) {
  event.preventDefault();
  const data = formData(event.target);
  const payload = {
    title: data.title,
    exercises: [
      {
        exercise_id: Number(data.exercise_id),
        exercise_name: data.exercise_name,
        sets: [
          {
            weight_kg: Number(data.weight_kg),
            reps: Number(data.reps),
            completed: event.target.elements.completed.checked,
          },
        ],
      },
    ],
  };
  const workout = await request("/api/v1/workouts", {
    method: "POST",
    headers: headers(),
    body: JSON.stringify(payload),
  });
  state.latestWorkoutId = workout.id;
  await loadWorkouts();
}

async function loadWorkouts() {
  const workouts = await request("/api/v1/workouts", { headers: headers(false) });
  state.latestWorkoutId = workouts[0]?.id || state.latestWorkoutId;
  $("#workoutList").classList.toggle("empty", workouts.length === 0);
  $("#workoutList").innerHTML =
    workouts.length === 0
      ? "История пока пуста."
      : workouts
          .map(
            (workout) => `
              <div class="item">
                <strong>#${workout.id} ${workout.title}</strong>
                <small>${workout.status} · ${new Date(workout.created_at).toLocaleString()}</small>
              </div>
            `,
          )
          .join("");
}

async function completeLatest() {
  if (!state.latestWorkoutId) {
    await loadWorkouts();
  }
  if (!state.latestWorkoutId) {
    log({ error: "Нет тренировки для завершения" });
    return;
  }
  const stats = await request(`/api/v1/workouts/${state.latestWorkoutId}/complete`, {
    method: "POST",
    headers: headers(false),
  });
  state.stats = {
    workout_count: Number(state.stats.workout_count || 0) + 1,
    total_volume: Number(stats.total_volume || 0),
    completed_sets: Number(stats.completed_sets || 0),
  };
  renderStats();
  await loadWorkouts();
}

function renderStats() {
  $("#workoutCount").textContent = state.stats.workout_count || 0;
  $("#totalVolume").textContent = Math.round(Number(state.stats.total_volume || 0));
  $("#completedSets").textContent = state.stats.completed_sets || 0;
}

async function generateRecommendation() {
  const rec = await request("/api/v1/recommendations/generate", {
    method: "POST",
    headers: headers(),
    body: JSON.stringify({ goal: $("#profileForm").elements.goal.value, total_volume: Number(state.stats.total_volume || 0) }),
  });
  renderRecommendations([rec]);
}

async function loadRecommendations() {
  const items = await request("/api/v1/recommendations", { headers: headers(false) });
  renderRecommendations(items);
}

function renderRecommendations(items) {
  $("#recommendationList").classList.toggle("empty", items.length === 0);
  $("#recommendationList").innerHTML =
    items.length === 0
      ? "Рекомендаций пока нет."
      : items.map((item) => `<div class="item"><strong>${item.type}</strong><small>${item.message}</small></div>`).join("");
}

async function loadNotifications() {
  const items = await request("/api/v1/notifications", { headers: headers(false) });
  $("#notificationList").classList.toggle("empty", items.length === 0);
  $("#notificationList").innerHTML =
    items.length === 0
      ? "Уведомлений пока нет."
      : items.map((item) => `<div class="item"><strong>${item.type}</strong><small>${item.message}</small></div>`).join("");
}

async function checkHealth() {
  const services = [
    ["gateway", ""],
    ["auth", "http://localhost:8081"],
    ["profile", "http://localhost:8082"],
    ["exercise", "http://localhost:8083"],
    ["plan", "http://localhost:8084"],
    ["tracking", "http://localhost:8085"],
    ["analytics", "http://localhost:8086"],
    ["recommendation", "http://localhost:8087"],
    ["notification", "http://localhost:8088"],
    ["file", "http://localhost:8089"],
    ["audit", "http://localhost:8090"],
  ];
  const results = await Promise.all(
    services.map(async ([name, base]) => {
      try {
        const response = await fetch(`${base || apiBase()}/health`);
        return { name, ok: response.ok };
      } catch {
        return { name, ok: false };
      }
    }),
  );
  $("#healthList").innerHTML = results
    .map((item) => `<div class="health-pill ${item.ok ? "ok" : "fail"}"><strong>${item.name}</strong><span>${item.ok ? "ok" : "fail"}</span></div>`)
    .join("");
  log(results);
}

document.addEventListener("DOMContentLoaded", () => {
  if (!$("#apiBase").value && window.location.port !== "5173") {
    $("#apiBase").value = "http://localhost:8080";
  }
  updateSession();
  renderStats();

  $("#registerForm").addEventListener("submit", (event) => {
    event.preventDefault();
    authenticate("/api/v1/auth/register", event.target).catch((error) => log({ error: error.message }));
  });
  $("#loginForm").addEventListener("submit", (event) => {
    event.preventDefault();
    authenticate("/api/v1/auth/login", event.target).catch((error) => log({ error: error.message }));
  });
  $("#logoutBtn").addEventListener("click", () => {
    state.token = "";
    localStorage.removeItem("fittrack_token");
    updateSession();
  });
  $("#fillRegister").addEventListener("click", () => {
    const suffix = Math.floor(Math.random() * 10000);
    $("#registerForm").email.value = `user${suffix}@example.com`;
    $("#loginForm").email.value = $("#registerForm").email.value;
  });
  $("#profileForm").addEventListener("submit", saveProfile);
  $("#loadProfile").addEventListener("click", () => loadProfile().catch((error) => log({ error: error.message })));
  $("#loadExercises").addEventListener("click", () => loadExercises().catch((error) => log({ error: error.message })));
  $("#workoutForm").addEventListener("submit", (event) => createWorkout(event).catch((error) => log({ error: error.message })));
  $("#loadWorkouts").addEventListener("click", () => loadWorkouts().catch((error) => log({ error: error.message })));
  $("#completeLatest").addEventListener("click", () => completeLatest().catch((error) => log({ error: error.message })));
  $("#generateRecommendation").addEventListener("click", () => generateRecommendation().then(loadRecommendations).catch((error) => log({ error: error.message })));
  $("#loadNotifications").addEventListener("click", () => loadNotifications().catch((error) => log({ error: error.message })));
  $("#checkHealth").addEventListener("click", checkHealth);
  $("#clearLog").addEventListener("click", () => log({}));
});
