// Minimal client-side helpers for the forum (no frameworks)

function escapeHTML(s) {
  return (s ?? "")
    .toString()
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

async function getText(url) {
  const res = await fetch(url, { method: "GET" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return await res.text();
}

async function refreshPostsFromUrl(url) {
  const el = document.getElementById("posts");
  if (!el) return;

  el.innerHTML = `<div class="small">Loading...</div>`;
  const html = await getText(url);
  el.innerHTML = html;
}

document.addEventListener("DOMContentLoaded", () => {
  // Load latest posts into #posts if present
  if (document.getElementById("posts")) {
    refreshPostsFromUrl("/posts").catch(() => {
      document.getElementById("posts").innerHTML =
        `<div class="error">Failed to load posts</div>`;
    });
  }

  // Enhance /filters form (optional; keeps it functional without JS)
  const filterForm = document.querySelector('form[action="/filters"]');
  if (filterForm) {
    filterForm.addEventListener("submit", async (ev) => {
      ev.preventDefault();

      const formData = new FormData(filterForm);
      const params = new URLSearchParams();

      for (const [k, v] of formData.entries()) {
        const val = (v ?? "").toString().trim();
        if (val) params.set(k, val);
      }

      const url = "/filters" + (params.toString() ? "?" + params.toString() : "");
      try {
        await refreshPostsFromUrl(url);
      } catch (e) {
        const el = document.getElementById("posts");
        if (el) el.innerHTML = `<div class="error">Failed to load filtered posts</div>`;
      }
    });
  }
});
