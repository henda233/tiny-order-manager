// API 请求封装
// USE_MOCK === true 时走 MockData 模拟，否则走真实 HTTP 请求

const API = (() => {
  // ---------- 认证辅助 ----------
  function getSession() {
    return sessionStorage.getItem("loggedIn") === "true";
  }

  function setSession(val) {
    if (val) {
      sessionStorage.setItem("loggedIn", "true");
    } else {
      sessionStorage.removeItem("loggedIn");
    }
  }

  function requireAuth() {
    if (!getSession()) {
      window.location.href = "login.html";
      throw new Error("未登录");
    }
  }

  // ---------- 真实请求 ----------
  async function request(method, path, body) {
    const opts = {
      method,
      headers: { "Content-Type": "application/json" },
      credentials: "include",
    };
    if (body !== undefined) {
      opts.body = JSON.stringify(body);
    }
    const res = await fetch(BASE_URL + path, opts);
    if (res.status === 401) {
      setSession(false);
      window.location.href = "login.html";
      throw new Error("未登录");
    }
    if (!res.ok) {
      const text = await res.text();
      throw new Error(text || "请求失败");
    }
    const ct = res.headers.get("Content-Type") || "";
    if (ct.includes("application/json")) {
      return res.json();
    }
    return null;
  }

  // ---------- 认证 ----------
  async function login(username, password) {
    if (USE_MOCK) {
      // Mock 模式：任意账号密码均可登录
      if (!username || !password) {
        throw new Error("账号和密码不能为空");
      }
      setSession(true);
      return;
    }
    await request("POST", "/login", { username, password });
    setSession(true);
  }

  // ---------- 商品缓存（真实模式下 getItems 后填充，供 getItemName 等查找） ----------
  let itemsCache = [];

  // ---------- 商品 ----------
  async function getItems() {
    requireAuth();
    if (USE_MOCK) {
      itemsCache = MockData.getItems();
      return itemsCache;
    }
    itemsCache = await request("GET", "/items");
    return itemsCache;
  }

  async function addItem(data) {
    requireAuth();
    if (USE_MOCK) return MockData.addItem(data);
    return request("POST", "/items", data);
  }

  async function updateItem(id, data) {
    requireAuth();
    if (USE_MOCK) return MockData.updateItem(id, data);
    return request("PUT", "/items/" + id, data);
  }

  async function deleteItem(id) {
    requireAuth();
    if (USE_MOCK) return MockData.deleteItem(id);
    return request("DELETE", "/items/" + id);
  }

  // ---------- 订单 ----------
  async function getOrders() {
    requireAuth();
    if (USE_MOCK) return MockData.getOrders(false);
    return request("GET", "/orders");
  }

  async function getArchivedOrders() {
    requireAuth();
    if (USE_MOCK) return MockData.getOrders(true);
    return request("GET", "/orders/archived");
  }

  async function addOrder(data) {
    requireAuth();
    if (USE_MOCK) return MockData.addOrder(data);
    return request("POST", "/orders", data);
  }

  async function updateOrder(id, data) {
    requireAuth();
    if (USE_MOCK) return MockData.updateOrder(id, data);
    return request("PUT", "/orders/" + id, data);
  }

  async function deleteOrder(id) {
    requireAuth();
    if (USE_MOCK) return MockData.deleteOrder(id);
    return request("DELETE", "/orders/" + id);
  }

  async function archiveOrder(id) {
    requireAuth();
    if (USE_MOCK) return MockData.archiveOrder(id);
    return request("PUT", "/orders/" + id + "/archive");
  }

  async function unarchiveOrder(id) {
    requireAuth();
    if (USE_MOCK) return MockData.unarchiveOrder(id);
    return request("PUT", "/orders/" + id + "/unarchive");
  }

  async function resetOrderNum() {
    requireAuth();
    if (USE_MOCK) {
      MockData.resetOrderNum();
      return;
    }
    return request("POST", "/orders/reset-num");
  }

  // ---------- 辅助：从缓存中查找商品信息 ----------
  function getItemName(itemId) {
    if (USE_MOCK) return MockData.getItemName(itemId);
    const it = itemsCache.find((i) => i.itemId === itemId);
    return it ? it.itemName : "未知商品";
  }

  function getItemOptions(itemId) {
    if (USE_MOCK) return MockData.getItemOptions(itemId);
    const it = itemsCache.find((i) => i.itemId === itemId);
    return it ? it.options : [];
  }

  function getItemPrice(itemId) {
    if (USE_MOCK) return MockData.getItemPrice(itemId);
    const it = itemsCache.find((i) => i.itemId === itemId);
    return it ? it.price : 0;
  }

  return {
    getSession,
    setSession,
    requireAuth,
    login,
    getItems,
    addItem,
    updateItem,
    deleteItem,
    getOrders,
    getArchivedOrders,
    addOrder,
    updateOrder,
    deleteOrder,
    archiveOrder,
    unarchiveOrder,
    resetOrderNum,
    getItemName,
    getItemOptions,
    getItemPrice,
  };
})();

// ---------- 工具函数 ----------
function escapeHtml(str) {
  const div = document.createElement("div");
  div.textContent = str;
  return div.innerHTML;
}
