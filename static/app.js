async function loadProducts(categoryId) {
  let url = "/products";
  if (categoryId) {
    url = "/categories/" + categoryId + "/products";
  }

  const response = await fetch(url);
  const products = await response.json();

  let html = "";
  for (const p of products) {
    html += `<div class="col-md-3 mb-4">
      <div class="card h-100">
        <img src="${p.image_url}" class="card-img-top">
        <div class="card-body">
          <h5 class="card-title"><a href="/static/product.html?id=${p.id}">${p.name}</a></h5>
          <p class="card-text">${p.price} ₽</p>
          <button class="btn btn-primary" onclick="addToCart(${p.id})">В корзину</button>
        </div>
      </div>
    </div>`;
  }
  document.getElementById("products").innerHTML = html;
}

async function loadCategories() {
  const response = await fetch("/categories");
  const categories = await response.json();

  let html = `<button class="btn btn-outline-secondary me-2 mb-2" onclick="loadProducts()">Все</button>`;
  for (const c of categories) {
    html += `<button class="btn btn-outline-secondary me-2 mb-2" onclick="loadProducts(${c.id})">${c.name}</button>`;
  }
  document.getElementById("categories").innerHTML = html;
}

loadCategories();
loadProducts();
