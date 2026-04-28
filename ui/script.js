const API = "";

// FORM SUBMIT
document.getElementById("feedbackForm").addEventListener("submit", async (e) => {
  e.preventDefault();

  const data = {
    name: document.getElementById("name").value,
    email: document.getElementById("email").value,
    subject: document.getElementById("subject").value,
    message: document.getElementById("message").value
  };

  await fetch(`/feedback`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data)
  });

  alert("Submitted");

  document.getElementById("feedbackForm").reset(); // optional cleanup
  loadFeedback();
});

// LOAD ALL
async function loadFeedback() {
  const res = await fetch(`/feedback`);
  const data = await res.json();

  const list = document.getElementById("feedbackList");
  list.innerHTML = "";

  data.forEach(f => {
    list.innerHTML += `
      <div class="card">
        <strong>${f.name || "No Name"}</strong> (${f.email})<br>
        ${f.subject}<br>
        ${f.message}<br>
        <button onclick="deleteFeedback(${f.id})">Delete</button>
      </div>
    `;
  });
}

// DELETE
async function deleteFeedback(id) {
  await fetch(`/feedback/${id}`, { method: "DELETE" });
  loadFeedback();
}

// CLEAN FILTER DISPLAY
function renderList(title, data) {
  let html = `<h4>${title}</h4>`;

  data.forEach(item => {
    html += `<div class="card">${item || "No Data"}</div>`;
  });

  document.getElementById("filterOutput").innerHTML = html;
}

// FILTERS
async function showNames() {
  const res = await fetch(`/feedback/names`);
  const data = await res.json();
  renderList("Names", data);
}

async function showEmails() {
  const res = await fetch(`/feedback/emails`);
  const data = await res.json();
  renderList("Emails", data);
}

async function showSubjects() {
  const res = await fetch(`/feedback/subjects`);
  const data = await res.json();
  renderList("Subjects", data);
}

async function showMessages() {
  const res = await fetch(`/feedback/messages`);
  const data = await res.json();
  renderList("Messages", data);
}

// INITIAL LOAD
loadFeedback();