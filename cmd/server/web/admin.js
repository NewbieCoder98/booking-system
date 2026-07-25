const loginForm = document.getElementById('login-form');
const loginError = document.getElementById('login-error');
const bookingsSection = document.getElementById('bookings-section');
const tableBody = document.querySelector('#bookings-table tbody');

// Basic Auth credentials, held only in memory for this page load — never
// persisted to localStorage/sessionStorage. Re-entering them on refresh
// is a small inconvenience worth accepting for not storing credentials
// in the browser at all.
let authHeader = null;

loginForm.addEventListener('submit', async (e) => {
  e.preventDefault();
  const user = document.getElementById('admin-user').value;
  const pass = document.getElementById('admin-pass').value;
  authHeader = 'Basic ' + btoa(`${user}:${pass}`);

  const ok = await loadBookings();
  if (ok) {
    loginForm.hidden = true;
    bookingsSection.hidden = false;
  }
});

async function loadBookings() {
  loginError.hidden = true;

  const res = await fetch('/api/admin/bookings', {
    headers: { Authorization: authHeader },
  });

  if (res.status === 401) {
    loginError.textContent = 'Invalid admin credentials.';
    loginError.hidden = false;
    return false;
  }

  const bookings = await res.json();
  renderBookings(bookings);
  return true;
}

function renderBookings(bookings) {
  if (bookings.length === 0) {
    tableBody.innerHTML = '<tr><td colspan="7">No bookings yet.</td></tr>';
    return;
  }

  tableBody.innerHTML = bookings
    .map(b => {
      // Compact format ("Jul 24, 05:30 PM") instead of the default
      // toLocaleString() output, which is long enough to wrap onto
      // three lines in a narrow table column.
      const when = new Date(b.start_time).toLocaleString([], {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      });
      const cancelBtn = b.status === 'confirmed'
        ? `<button class="cancel-btn" data-id="${b.id}">Cancel</button>`
        : '';
      return `<tr>
        <td>${when}</td>
        <td>${b.customer_name}</td>
        <td>${b.customer_email}</td>
        <td>${b.service_id}</td>
        <td>${b.stylist_id}</td>
        <td>${b.status}</td>
        <td>${cancelBtn}</td>
      </tr>`;
    })
    .join('');

  document.querySelectorAll('.cancel-btn').forEach(btn => {
    btn.addEventListener('click', async () => {
      await fetch(`/api/admin/bookings/${btn.dataset.id}/cancel`, {
        method: 'POST',
        headers: { Authorization: authHeader },
      });
      loadBookings();
    });
  });
}
