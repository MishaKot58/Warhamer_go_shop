let categories = [];

async function send(method, url, data) {
  const response = await fetch(url, {
    method: method,
    headers: { "Content-Type": "application/json" },
    body: data ? JSON.stringify(data) : undefined,
  });
  if (response.status === 401 || response.status === 403) {
    location.href = "/static/login.html";
    return false;
  }
  if (!response.ok) {
    const result = await response.json();
    alert(result.error);
    return false;
  }
  return true;
}

function categoryOptions(selectedId) {
  let html = "";
  for (const c of categories) {
    const selected = c.id === selectedId ? "selected" : "";
    html += `<option value="${c.id}" ${selected}>${c.name}</option>`;
  }
  return html;
}

async function load() {
  categories = await (await fetch("/categories")).json();
  const products = await (await fetch("/products")).json();

  let html = "";
  for (const c of categories) {
    html += `<div class="card card-body mb-2">
      <input class="form-control mb-2" id="cat_${c.id}" value="${c.name}">
      <button class="btn btn-primary btn-sm mb-1" onclick="saveCategory(${c.id})">Сохранить</button>
      <button class="btn btn-danger btn-sm" onclick="deleteCategory(${c.id})">Удалить</button>
    </div>`;
  }
  document.getElementById("categories").innerHTML = html;
  document.getElementById("p_category").innerHTML = categoryOptions();

  html = "";
  for (const p of products) {
    html += `<div class="card card-body mb-2">
      <input class="form-control mb-2" id="name_${p.id}" value="${p.name}">
      <select class="form-select mb-2" id="category_${p.id}">${categoryOptions(p.category_id)}</select>
      <input class="form-control mb-2" id="price_${p.id}" type="number" value="${p.price}">
      <input class="form-control mb-2" id="stock_${p.id}" type="number" value="${p.stock}">
      <textarea class="form-control mb-2" id="description_${p.id}">${p.description}</textarea>
      <input class="form-control mb-2" id="image_${p.id}" value="${p.image_url}">
      <button class="btn btn-primary btn-sm mb-1" onclick="saveProduct(${p.id})">Сохранить</button>
      <button class="btn btn-danger btn-sm" onclick="deleteProduct(${p.id})">Удалить</button>
    </div>`;
  }
  document.getElementById("products").innerHTML = html;
}

async function createCategory(event) {
  event.preventDefault();
  const name = document.getElementById("new_category").value;
  if (await send("POST", "/categories", { name: name })) load();
}

async function saveCategory(id) {
  const name = document.getElementById("cat_" + id).value;
  if (await send("PUT", "/categories/" + id, { name: name })) load();
}

async function deleteCategory(id) {
  if (confirm("Удалить категорию?") && (await send("DELETE", "/categories/" + id))) load();
}

async function createProduct(event) {
  event.preventDefault();
  const product = {
    name: document.getElementById("p_name").value,
    category_id: Number(document.getElementById("p_category").value),
    price: Number(document.getElementById("p_price").value),
    stock: Number(document.getElementById("p_stock").value),
    description: document.getElementById("p_description").value,
    image_url: document.getElementById("p_image").value,
  };
  if (await send("POST", "/product", product)) {
    event.target.reset();
    load();
  }
}

async function saveProduct(id) {
  const product = {
    name: document.getElementById("name_" + id).value,
    category_id: Number(document.getElementById("category_" + id).value),
    price: Number(document.getElementById("price_" + id).value),
    stock: Number(document.getElementById("stock_" + id).value),
    description: document.getElementById("description_" + id).value,
    image_url: document.getElementById("image_" + id).value,
  };
  if (await send("PUT", "/products/" + id, product)) load();
}

async function deleteProduct(id) {
  if (confirm("Удалить товар?") && (await send("DELETE", "/products/" + id))) load();
}

load();
