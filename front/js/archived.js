// 归档订单统计页面逻辑

document.addEventListener("DOMContentLoaded", () => {
  // 认证检查
  API.requireAuth();

  // ---------- DOM ----------
  const statsTotal = document.getElementById("statsTotal");
  const statsTotalPrice = document.getElementById("statsTotalPrice");
  const statsByItem = document.getElementById("statsByItem");
  const archivedTableBody = document.getElementById("archivedTableBody");
  const emptyState = document.getElementById("emptyState");

  // 确认对话框
  const confirmOverlay = document.getElementById("confirmOverlay");
  const confirmMsg = document.getElementById("confirmMsg");
  const btnConfirmCancel = document.getElementById("btnConfirmCancel");
  const btnConfirmOk = document.getElementById("btnConfirmOk");

  // ---------- 状态 ----------
  let resolveConfirm = null;

  // ---------- Toast ----------
  function showToast(msg) {
    const el = document.createElement("div");
    el.className = "toast";
    el.textContent = msg;
    document.body.appendChild(el);
    setTimeout(() => el.remove(), 2200);
  }

  // ---------- 确认对话框 ----------
  function confirm(msg) {
    return new Promise((resolve) => {
      resolveConfirm = resolve;
      confirmMsg.textContent = msg;
      confirmOverlay.classList.add("active");
    });
  }

  btnConfirmOk.addEventListener("click", () => {
    confirmOverlay.classList.remove("active");
    if (resolveConfirm) resolveConfirm(true);
  });

  btnConfirmCancel.addEventListener("click", () => {
    confirmOverlay.classList.remove("active");
    if (resolveConfirm) resolveConfirm(false);
  });

  // ---------- 渲染统计摘要 ----------
  function renderStats(orders) {
    // 归档订单总数
    statsTotal.innerHTML = `归档订单总数：<span class="count">${orders.length}</span>`;

    // 按商品分组统计
    const groupMap = new Map();
    let totalPrice = 0;

    orders.forEach((order) => {
      const itemId = order.itemId;
      const price = API.getItemPrice(itemId);
      totalPrice += price;

      if (!groupMap.has(itemId)) {
        groupMap.set(itemId, {
          itemName: API.getItemName(itemId),
          count: 0,
          subtotal: 0,
        });
      }
      const group = groupMap.get(itemId);
      group.count++;
      group.subtotal += price;
    });

    // 总金额
    statsTotalPrice.innerHTML = `总金额：<span class="count">¥${totalPrice.toFixed(2)}</span>`;

    // 按商品明细
    statsByItem.innerHTML = "";
    if (groupMap.size === 0) {
      return;
    }

    groupMap.forEach((info) => {
      const li = document.createElement("li");
      li.innerHTML = `
        <span class="item-name">${escapeHtml(info.itemName)}</span>
        <span class="item-count">${info.count} 单  ¥${info.subtotal.toFixed(2)}</span>
      `;
      statsByItem.appendChild(li);
    });
  }

  // ---------- 渲染表格 ----------
  function renderTable(orders) {
    archivedTableBody.innerHTML = "";

    if (orders.length === 0) {
      emptyState.style.display = "block";
      return;
    }
    emptyState.style.display = "none";

    orders.forEach((order) => {
      const itemName = API.getItemName(order.itemId);
      const allOptions = API.getItemOptions(order.itemId);
      const selected =
        (order.orderOptions || [])
          .map((checked, i) => (checked ? allOptions[i] : null))
          .filter(Boolean)
          .join("、") || "-";

      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td>${escapeHtml(itemName)}</td>
        <td>${escapeHtml(selected)}</td>
        <td class="price">¥${API.getItemPrice(order.itemId).toFixed(2)}</td>
        <td>${escapeHtml(order.notice || "-")}</td>
        <td>${order.orderTime}</td>
        <td>${order.editTime}</td>
        <td class="actions">
          <button class="btn btn-success btn-sm btn-unarchive" data-id="${order.orderId}">取消归档</button>
        </td>
      `;
      archivedTableBody.appendChild(tr);
    });
  }

  // ---------- 加载并渲染 ----------
  async function loadPage() {
    // 加载商品缓存，供 getItemName/getItemOptions/getItemPrice 使用
    await API.getItems();

    const orders = await API.getArchivedOrders();
    renderStats(orders);
    renderTable(orders);
  }

  // ---------- 事件绑定 ----------

  // 表格操作（事件委托）
  archivedTableBody.addEventListener("click", async (e) => {
    const btn = e.target.closest("button");
    if (!btn) return;

    const id = parseInt(btn.dataset.id);
    if (!id) return;

    if (btn.classList.contains("btn-unarchive")) {
      const ok = await confirm(
        "确定要取消归档该订单吗？\n订单将恢复到订单管理页面。"
      );
      if (!ok) return;
      try {
        await API.unarchiveOrder(id);
        showToast("已取消归档");
        await loadPage();
      } catch (err) {
        showToast(err.message || "操作失败");
      }
    }
  });

  // ---------- 初始加载 ----------
  loadPage();
});
