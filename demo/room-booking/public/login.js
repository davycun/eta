import { client, remember, currentUser } from "./session.js";
const form = document.querySelector("form");
const error = form.querySelector(".error");
const button = form.querySelector("button");
if (new URLSearchParams(location.search).has("expired"))
  error.textContent = "会话已过期，请重新登录。";
form.onsubmit = async (event) => {
  event.preventDefault();
  if (button.disabled) return;
  button.disabled = true;
  button.textContent = "正在登录…";
  error.textContent = "";
  try {
    const { username, password } = Object.fromEntries(new FormData(form));
    remember(await client.login(username, password));
    form.reset();
    location.replace("./");
  } catch (e) {
    error.textContent =
      e instanceof TypeError ? "连接失败，请检查网络后重试。" : e.message;
    form.elements.password.value = "";
    form.elements.password.focus();
    button.disabled = false;
    button.textContent = "登录";
  }
};

if (currentUser()) location.replace("./");
else button.disabled = false;
