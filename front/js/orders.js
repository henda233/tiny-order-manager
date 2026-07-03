// 订单管理页面逻辑

document.addEventListener("DOMContentLoaded", () => {
  // 认证检查
  API.requireAuth();

  // ---------- DOM ----------
  const ordersTableBody = document.getElementById("ordersTableBody");
  const emptyState = document.getElementById("emptyState");
  const btnAdd = document.getElementById("btnAdd");
  const btnResetNum = document.getElementById("btnResetNum");

  // Modal
  const modalOverlay = document.getElementById("orderModalOverlay");
  const modalTitle = document.getElementById("orderModalTitle");
  const orderForm = document.getElementById("orderForm");
  const orderItemSelect = document.getElementById("orderItem");
  const optionsGroup = document.getElementById("optionsGroup");
  const optionCheckboxList = document.getElementById("optionCheckboxList");
  const orderPriceInput = document.getElementById("orderPrice");
  const orderNoticeInput = document.getElementById("orderNotice");
  const btnOrderCancel = document.getElementById("btnOrderCancel");

  // 确认对话框
  const confirmOverlay = document.getElementById("confirmOverlay");
  const confirmMsg = document.getElementById("confirmMsg");
  const btnConfirmCancel = document.getElementById("btnConfirmCancel");
  const btnConfirmOk = document.getElementById("btnConfirmOk");

  // ---------- 状态 ----------
  let editingOrderId = null;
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

  // ---------- 渲染表格 ----------
  async function renderTable() {
    const orders = await API.getOrders();
    ordersTableBody.innerHTML = "";

    if (orders.length === 0) {
      emptyState.style.display = "block";
      return;
    }
    emptyState.style.display = "none";

    orders.forEach((order) => {
      const itemName = API.getItemName(order.itemId);
      const allOptions = API.getItemOptions(order.itemId);
      const selected = (order.orderOptions || [])
        .map((checked, i) => (checked ? allOptions[i] : null))
        .filter(Boolean)
        .join("、") || "-";

      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td>#${order.orderNum}</td>
        <td>${escapeHtml(itemName)}</td>
        <td>${escapeHtml(selected)}</td>
        <td class="price">¥${API.getItemPrice(order.itemId).toFixed(2)}</td>
        <td>${escapeHtml(order.notice || "-")}</td>
        <td>${order.orderTime}</td>
        <td>${order.editTime}</td>
        <td class="actions">
          <button class="btn btn-outline btn-sm btn-edit" data-id="${order.orderId}">修改</button>
          <button class="btn btn-success btn-sm btn-archive" data-id="${order.orderId}">归档</button>
          <button class="btn btn-danger btn-sm btn-delete" data-id="${order.orderId}">删除</button>
        </td>
      `;
      ordersTableBody.appendChild(tr);
    });
  }

  // ---------- 加载商品下拉 ----------
  async function loadItemOptions() {
    const items = await API.getItems();
    // 保留第一个 "请选择" option
    orderItemSelect.innerHTML = '<option value="">-- 请选择商品 --</option>';
    items.forEach((item) => {
      const opt = document.createElement("option");
      opt.value = item.itemId;
      opt.textContent = item.itemName + "（¥" + item.price.toFixed(2) + "）";
      orderItemSelect.appendChild(opt);
    });
  }

  // ---------- 商品切换 → 更新选项 checkboxes + 价格 ----------
  orderItemSelect.addEventListener("change", () => {
    const itemId = parseInt(orderItemSelect.value);
    if (!itemId) {
      optionsGroup.style.display = "none";
      optionCheckboxList.innerHTML = "";
      orderPriceInput.value = "";
      return;
    }

    const options = API.getItemOptions(itemId);
    const price = API.getItemPrice(itemId);

    optionsGroup.style.display = "block";
    optionCheckboxList.innerHTML = "";
    options.forEach((opt, i) => {
      const li = document.createElement("li");
      li.innerHTML = `
        <label>
          <input type="checkbox" value="${i}" class="opt-checkbox" />
          ${escapeHtml(opt)}
        </label>
      `;
      optionCheckboxList.appendChild(li);
    });

    // 仅在新增模式下预填价格
    if (!editingOrderId) {
      orderPriceInput.value = price.toFixed(2);
    }
  });

  // ---------- 获取选中选项 ----------
  function getCheckedOptions() {
    const cbs = optionCheckboxList.querySelectorAll(".opt-checkbox");
    return Array.from(cbs).map((cb) => cb.checked);
  }

  // ---------- Modal ----------
  async function openModal(title, data) {
    await loadItemOptions();
    modalTitle.textContent = title;
    editingOrderId = data ? data.orderId : null;

    if (data) {
      orderItemSelect.value = data.itemId;
      // 触发 change 以加载 options
      orderItemSelect.dispatchEvent(new Event("change"));
      orderPriceInput.value = API.getItemPrice(data.itemId).toFixed(2);
      orderNoticeInput.value = data.notice || "";

      // 回填 checkbox（需要等 DOM 更新）
      setTimeout(() => {
        const cbs = optionCheckboxList.querySelectorAll(".opt-checkbox");
        cbs.forEach((cb, i) => {
          cb.checked = data.orderOptions[i] || false;
        });
      }, 0);
    } else {
      orderItemSelect.value = "";
      optionsGroup.style.display = "none";
      optionCheckboxList.innerHTML = "";
      orderPriceInput.value = "";
      orderNoticeInput.value = "";
    }

    modalOverlay.classList.add("active");
  }

  function closeModal() {
    modalOverlay.classList.remove("active");
    editingOrderId = null;
  }

  // ---------- 事件绑定 ----------
  btnAdd.addEventListener("click", () => openModal("新增订单"));

  btnResetNum.addEventListener("click", async () => {
    const ok = await confirm("确定要重置订单号吗？\n订单号将从 1 开始重新计数。");
    if (!ok) return;
    try {
      await API.resetOrderNum();
      showToast("订单号已重置");
      await renderTable();
    } catch (err) {
      showToast(err.message || "重置失败");
    }
  });

  btnOrderCancel.addEventListener("click", closeModal);

  modalOverlay.addEventListener("click", (e) => {
    if (e.target === modalOverlay) closeModal();
  });

  orderForm.addEventListener("submit", async (e) => {
    e.preventDefault();

    const itemId = parseInt(orderItemSelect.value);
    const orderOptions = getCheckedOptions();
    const notice = orderNoticeInput.value.trim();

    if (!itemId) {
      showToast("请选择商品");
      return;
    }

    const payload = { itemId, orderOptions, notice };

    try {
      if (editingOrderId) {
        await API.updateOrder(editingOrderId, payload);
        showToast("修改成功");
      } else {
        await API.addOrder(payload);
        showToast("下单成功");
      }
      closeModal();
      await renderTable();
    } catch (err) {
      showToast(err.message || "操作失败");
    }
  });

  // 表格操作（事件委托）
  ordersTableBody.addEventListener("click", async (e) => {
    const btn = e.target.closest("button");
    if (!btn) return;

    const id = parseInt(btn.dataset.id);
    if (!id) return;

    if (btn.classList.contains("btn-edit")) {
      const orders = await API.getOrders();
      const order = orders.find((o) => o.orderId === id);
      if (order) await openModal("修改订单", order);
    }

    if (btn.classList.contains("btn-archive")) {
      const ok = await confirm("确定要归档该订单吗？\n归档后将从本页面移除。");
      if (!ok) return;
      try {
        await API.archiveOrder(id);
        showToast("已归档");
        await renderTable();
      } catch (err) {
        showToast(err.message || "归档失败");
      }
    }

    if (btn.classList.contains("btn-delete")) {
      const ok = await confirm("确定要删除该订单吗？\n删除后不可恢复。");
      if (!ok) return;
      try {
        await API.deleteOrder(id);
        showToast("已删除");
        await renderTable();
      } catch (err) {
        showToast(err.message || "删除失败");
      }
    }
  });

  // ---------- 初始加载 ----------
  (async () => {
    await API.getItems(); // 填充商品缓存，供 getItemName/getItemOptions/getItemPrice 使用
    renderTable();
  })();
});
