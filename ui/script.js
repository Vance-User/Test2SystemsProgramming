const API = ""; // SAME DOMAIN NOW

document.getElementById("feedbackForm").addEventListener("submit", async (e) => {
  e.preventDefault();

  const data = {
    name: name.value,
    email: email.value,
    subject: subject.value,
    message: message.value
  };

  await fetch(`/feedback`, {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(data)
  });

  alert("Submitted");
  loadFeedback();
});

async function loadFeedback() {
  const res = await fetch(`/feedback`);
  const data = await res.json();

  feedbackList.innerHTML = "";

  data.forEach(f => {
    feedbackList.innerHTML += `
      <div class="card">
        <strong>${f.name}</strong> (${f.email})<br>
        ${f.subject}<br>
        ${f.message}<br>
        <button onclick="deleteFeedback(${f.id})">Delete</button>
      </div>
    `;
  });
}

async function deleteFeedback(id) {
  await fetch(`/feedback/${id}`, { method: "DELETE" });
  loadFeedback();
}

// FILTERS
async function showNames() {
  const res = await fetch(`/feedback/names`);
  const data = await res.json();
  filterOutput.innerHTML = data.join("<br>");
}

async function showEmails() {
  const res = await fetch(`/feedback/emails`);
  const data = await res.json();
  filterOutput.innerHTML = data.join("<br>");
}

async function showSubjects() {
  const res = await fetch(`/feedback/subjects`);
  const data = await res.json();
  filterOutput.innerHTML = data.join("<br>");
}

async function showMessages() {
  const res = await fetch(`/feedback/messages`);
  const data = await res.json();
  filterOutput.innerHTML = data.join("<br>");
}

loadFeedback();