async function showCart() {
  const response = await fetch("/products");
  const products = await response.json();
  const cart = getCart();

  let html = "";
  let total = 0;
  for (const item of cart) {
    const p = products.find(function (x) {
      return x.id === item.product_id;
    });
    if (!p) continue;
    total += p.price * item.quantity;
    html += `<tr>
      <td><img src="${p.image_url}" width="60"></td>
      <td>${p.name}</td>
      <td>${p.price} ₽</td>
      <td>
        <button class="btn btn-sm btn-secondary" onclick="changeQuantity(${p.id}, -1)">-</button>
        ${item.quantity}
        <button class="btn btn-sm btn-secondary" onclick="changeQuantity(${p.id}, 1)">+</button>
      </td>
      <td><button class="btn btn-sm btn-danger" onclick="removeItem(${p.id})">Удалить</button></td>
    </tr>`;
  }

  if (cart.length === 0) {
    document.getElementById("items").innerHTML = "<p>Корзина пуста</p>";
  } else {
    document.getElementById("items").innerHTML =
      `<table class="table"><tr><th></th><th>Товар</th><th>Цена</th><th>Кол-во</th><th></th></tr>${html}</table>`;
  }
  document.getElementById("total").innerHTML = "Итого: " + total + " ₽";
  document.getElementById("order-form").hidden = cart.length === 0;
}

function changeQuantity(productId, delta) {
  const cart = getCart();
  const item = cart.find(function (i) {
    return i.product_id === productId;
  });
  item.quantity += delta;
  saveCart(cart.filter(function (i) {
    return i.quantity > 0;
  }));
  showCart();
  loadHeader();
}

function removeItem(productId) {
  saveCart(getCart().filter(function (i) {
    return i.product_id !== productId;
  }));
  showCart();
  loadHeader();
}

async function makeOrder(event) {
  event.preventDefault();

  const response = await fetch("/orders", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      full_name: document.getElementById("full_name").value,
      phone: document.getElementById("phone").value,
      address: document.getElementById("address").value,
      items: getCart(),
    }),
  });

  if (response.status === 401) {
    location.href = "/static/login.html";
    return;
  }

  const result = await response.json();
  if (!response.ok) {
    alert(result.error);
    return;
  }

  saveCart([]);
  alert("Заказ №" + result.order_id + " оформлен на " + result.total_amount + " ₽");
  location.href = "/";
}

showCart();
