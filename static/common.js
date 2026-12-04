function getCart() {
  return JSON.parse(localStorage.getItem("cart") || "[]");
}

function saveCart(cart) {
  localStorage.setItem("cart", JSON.stringify(cart));
}

function addToCart(productId) {
  const cart = getCart();
  const item = cart.find(function (i) {
    return i.product_id === productId;
  });
  if (item) {
    item.quantity++;
  } else {
    cart.push({ product_id: productId, quantity: 1 });
  }
  saveCart(cart);
  loadHeader();
}

async function logout() {
  await fetch("/auth/logout", { method: "POST" });
  location.href = "/";
}

async function loadHeader() {
  let count = 0;
  for (const item of getCart()) {
    count += item.quantity;
  }

  let html = `<nav class="navbar navbar-expand navbar-dark bg-dark px-3">
    <a class="navbar-brand" href="/">Warhammer Shop</a>
    <div class="navbar-nav me-auto">
      <a class="nav-link" href="/">Каталог</a>
      <a class="nav-link" href="/static/cart.html">Корзина (${count})</a>`;

  const response = await fetch("/auth/me");
  if (response.ok) {
    const user = await response.json();
    if (user.role === "admin") {
      html += `<a class="nav-link" href="/static/admin.html">Товары</a>
      <a class="nav-link" href="/static/admin-orders.html">Заказы</a>`;
    }
    html += `</div>
    <span class="navbar-text me-3">${user.full_name}</span>
    <button class="btn btn-outline-light btn-sm" onclick="logout()">Выйти</button>`;
  } else {
    html += `</div>
    <a class="btn btn-outline-light btn-sm" href="/static/login.html">Войти</a>`;
  }
  html += "</nav>";

  document.getElementById("header").innerHTML = html;
}

loadHeader();
