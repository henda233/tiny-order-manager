// 登录页面逻辑

document.addEventListener("DOMContentLoaded", () => {
  // 已登录则跳转
  if (API.getSession()) {
    window.location.href = "orders.html";
    return;
  }

  const form = document.getElementById("loginForm");
  const errorMsg = document.getElementById("errorMsg");
  const usernameInput = document.getElementById("username");
  const passwordInput = document.getElementById("password");

  form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const username = usernameInput.value.trim();
    const password = passwordInput.value;

    // 隐藏旧错误
    errorMsg.classList.remove("show");
    errorMsg.textContent = "";

    try {
      await API.login(username, password);
      window.location.href = "orders.html";
    } catch (err) {
      errorMsg.textContent = err.message || "登录失败，请重试";
      errorMsg.classList.add("show");
    }
  });
});
