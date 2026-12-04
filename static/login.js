let isRegister = false;

function switchMode() {
  isRegister = !isRegister;
  document.getElementById("title").innerHTML = isRegister ? "Регистрация" : "Вход";
  document.getElementById("submit").innerHTML = isRegister ? "Создать аккаунт" : "Войти";
  document.getElementById("switch").innerHTML = isRegister ? "Уже есть аккаунт" : "Регистрация";
  document.getElementById("full_name").hidden = !isRegister;
}

async function send(url, data) {
  const response = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  const result = await response.json();
  if (!response.ok) {
    alert(result.error);
    return false;
  }
  return true;
}

async function submitForm(event) {
  event.preventDefault();
  const data = {
    full_name: document.getElementById("full_name").value,
    email: document.getElementById("email").value,
    password: document.getElementById("password").value,
  };

  if (isRegister && !(await send("/auth/register", data))) return;
  if (await send("/auth/login", data)) {
    location.href = "/";
  }
}
