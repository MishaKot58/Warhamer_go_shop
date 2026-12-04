const statuses = {
  new: "Новый",
  processing: "В обработке",
  shipped: "Отправлен",
  completed: "Завершён",
  cancelled: "Отменён",
};

async function loadOrders() {
  const response = await fetch("/admin/orders");
  if (!response.ok) {
    location.href = "/static/login.html";
    return;
  }
  const orders = await response.json();

  let html = "";
  for (const o of orders) {
    let options = "";
    for (const key in statuses) {
      const selected = key === o.status ? "selected" : "";
      options += `<option value="${key}" ${selected}>${statuses[key]}</option>`;
    }

    let items = "";
    for (const i of o.items) {
      items += `<li>${i.product_name} — ${i.quantity} шт.</li>`;
    }

    html += `<div class="card card-body mb-3">
      <h3>Заказ №${o.id}, ${o.full_name}</h3>
      <p>${o.phone}, ${o.address}</p>
      <ul>${items}</ul>
      <p>Сумма: ${o.total_amount} ₽</p>
      <select class="form-select w-auto" onchange="changeStatus(${o.id}, this.value)">${options}</select>
    </div>`;
  }
  document.getElementById("orders").innerHTML = html || "<p>Заказов нет</p>";
}

async function changeStatus(id, status) {
  const response = await fetch("/admin/orders/" + id, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ status: status }),
  });
  if (!response.ok) {
    alert("Не удалось изменить статус");
    loadOrders();
  }
}

loadOrders();
