const servicesSelect = document.getElementById('service');
const stylistsSelect = document.getElementById('stylist');
const dateInput = document.getElementById('date');
const checkBtn = document.getElementById('check-availability');
const slotsContainer = document.getElementById('slots');
const bookingForm = document.getElementById('booking-form');
const messageEl = document.getElementById('message');

let selectedSlot = null;

function showMessage(text, isError) {
  if (!text) {
    messageEl.hidden = true;
    return;
  }
  messageEl.textContent = text;
  messageEl.className = 'message ' + (isError ? 'error' : 'success');
  messageEl.hidden = false;
}

async function loadServices() {
  const res = await fetch('/api/services');
  const services = await res.json();
  servicesSelect.innerHTML = services
    .map(s => `<option value="${s.id}">${s.name} (${s.duration_minutes} min, $${(s.price_cents / 100).toFixed(2)})</option>`)
    .join('');
}

async function loadStylists() {
  const res = await fetch('/api/stylists');
  const stylists = await res.json();
  stylistsSelect.innerHTML = stylists
    .map(s => `<option value="${s.id}">${s.name}</option>`)
    .join('');
}

checkBtn.addEventListener('click', async () => {
  showMessage('', false);
  bookingForm.hidden = true;
  selectedSlot = null;

  if (!dateInput.value) {
    showMessage('Pick a date first.', true);
    return;
  }

  const params = new URLSearchParams({
    stylist_id: stylistsSelect.value,
    service_id: servicesSelect.value,
    date: dateInput.value,
  });

  const res = await fetch(`/api/availability?${params}`);
  if (!res.ok) {
    const err = await res.json();
    showMessage(err.error || 'Could not load availability.', true);
    return;
  }

  const data = await res.json();
  renderSlots(data.slots);
});

function renderSlots(slots) {
  if (slots.length === 0) {
    slotsContainer.innerHTML = '<p>No available slots that day. Try another date.</p>';
    return;
  }

  slotsContainer.innerHTML = slots
    .map(s => {
      const time = new Date(s).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
      return `<button type="button" class="slot" data-time="${s}">${time}</button>`;
    })
    .join('');

  document.querySelectorAll('.slot').forEach(btn => {
    btn.addEventListener('click', () => {
      document.querySelectorAll('.slot').forEach(b => b.classList.remove('selected'));
      btn.classList.add('selected');
      selectedSlot = btn.dataset.time;
      bookingForm.hidden = false;
    });
  });
}

bookingForm.addEventListener('submit', async (e) => {
  e.preventDefault();

  if (!selectedSlot) {
    showMessage('Pick a time slot first.', true);
    return;
  }

  const payload = {
    customer_name: document.getElementById('name').value,
    customer_email: document.getElementById('email').value,
    customer_phone: document.getElementById('phone').value,
    service_id: servicesSelect.value,
    stylist_id: stylistsSelect.value,
    start_time: selectedSlot,
  };

  const res = await fetch('/api/bookings', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });

  if (!res.ok) {
    const err = await res.json();
    showMessage(err.error || 'Could not create booking.', true);
    return;
  }

  const created = await res.json();
  const when = new Date(created.start_time).toLocaleString();
  showMessage(`Booked! Confirmation for ${created.customer_name} at ${when}.`, false);

  bookingForm.reset();
  bookingForm.hidden = true;
  selectedSlot = null;
  slotsContainer.innerHTML = '';
});

dateInput.min = new Date().toISOString().split('T')[0];
loadServices();
loadStylists();
