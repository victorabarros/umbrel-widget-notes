const app = document.getElementById("app");

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function preview(body) {
  const line = String(body || "")
    .split("\n")
    .map((part) => part.trim())
    .find((part) => part.length > 0);
  return line || "Empty note";
}

async function api(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || "Request failed");
  }
  if (response.status === 204) {
    return null;
  }
  return response.json();
}

function renderError(error) {
  app.innerHTML = `<p class="muted">${escapeHtml(error.message || error)}</p>`;
}

function renderList(notes) {
  if (!notes.length) {
    app.innerHTML = `
      <div class="empty">
        <p>No notes yet.</p>
        <p class="muted">Create a note, then pin one to show it on the Umbrel home screen.</p>
        <p><a class="button primary" href="/new">Write a note</a></p>
      </div>
    `;
    return;
  }

  app.innerHTML = `<div class="list">${notes
    .map(
      (note) => `
        <article class="card">
          ${note.pinned ? '<div class="badge">Pinned on home screen</div>' : ""}
          <h2>${escapeHtml(note.title)}</h2>
          <p>${escapeHtml(preview(note.body))}</p>
          <div class="row">
            <a class="button" href="/n/${encodeURIComponent(note.id)}">Edit</a>
            ${
              note.pinned
                ? '<button type="button" data-unpin="1">Unpin</button>'
                : `<button type="button" data-pin="${escapeHtml(note.id)}">Pin</button>`
            }
            <button type="button" class="danger" data-delete="${escapeHtml(note.id)}">Delete</button>
          </div>
        </article>
      `
    )
    .join("")}</div>`;
}

function renderEditor(note) {
  const isNew = !note.id;
  app.innerHTML = `
    <form id="editor">
      <label for="title">Title</label>
      <input id="title" name="title" maxlength="120" required value="${escapeHtml(note.title || "")}" />
      <label for="body">Note</label>
      <textarea id="body" name="body">${escapeHtml(note.body || "")}</textarea>
      <div class="actions">
        <button class="primary" type="submit">Save</button>
        ${isNew ? "" : `<button type="button" id="pin">${note.pinned ? "Unpin" : "Pin to home screen"}</button>`}
        ${isNew ? "" : '<button type="button" class="danger" id="delete">Delete</button>'}
        <a class="button" href="/">Back</a>
      </div>
    </form>
  `;

  const form = document.getElementById("editor");
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const payload = {
      title: document.getElementById("title").value,
      body: document.getElementById("body").value,
    };
    try {
      const saved = isNew
        ? await api("/api/notes", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
          })
        : await api(`/api/notes/${encodeURIComponent(note.id)}`, {
            method: "PUT",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
          });
      location.href = `/n/${encodeURIComponent(saved.id)}`;
    } catch (error) {
      renderError(error);
    }
  });

  const pinButton = document.getElementById("pin");
  if (pinButton) {
    pinButton.addEventListener("click", async () => {
      try {
        if (note.pinned) {
          await api("/api/unpin", { method: "POST" });
        } else {
          await api(`/api/notes/${encodeURIComponent(note.id)}/pin`, { method: "POST" });
        }
        location.reload();
      } catch (error) {
        renderError(error);
      }
    });
  }

  const deleteButton = document.getElementById("delete");
  if (deleteButton) {
    deleteButton.addEventListener("click", async () => {
      if (!confirm("Delete this note?")) {
        return;
      }
      try {
        await api(`/api/notes/${encodeURIComponent(note.id)}`, { method: "DELETE" });
        location.href = "/";
      } catch (error) {
        renderError(error);
      }
    });
  }
}

async function boot() {
  const path = location.pathname;
  try {
    if (path === "/new") {
      renderEditor({ title: "", body: "" });
      return;
    }

    if (path === "/edit") {
      const notes = await api("/api/notes");
      const pinned = notes.find((note) => note.pinned);
      if (!pinned) {
        location.replace("/");
        return;
      }
      renderEditor(pinned);
      return;
    }

    const match = path.match(/^\/n\/([^/]+)$/);
    if (match) {
      const note = await api(`/api/notes/${encodeURIComponent(match[1])}`);
      renderEditor(note);
      return;
    }

    const notes = await api("/api/notes");
    renderList(notes);
  } catch (error) {
    renderError(error);
  }
}

app.addEventListener("click", async (event) => {
  const target = event.target;
  if (!(target instanceof HTMLElement)) {
    return;
  }
  try {
    if (target.dataset.pin) {
      await api(`/api/notes/${encodeURIComponent(target.dataset.pin)}/pin`, { method: "POST" });
      location.reload();
    } else if (target.dataset.unpin) {
      await api("/api/unpin", { method: "POST" });
      location.reload();
    } else if (target.dataset.delete) {
      if (!confirm("Delete this note?")) {
        return;
      }
      await api(`/api/notes/${encodeURIComponent(target.dataset.delete)}`, { method: "DELETE" });
      location.reload();
    }
  } catch (error) {
    renderError(error);
  }
});

boot();
