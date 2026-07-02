// 商品管理页面逻辑

document.addEventListener("DOMContentLoaded", () => {
  // 认证检查
  API.requireAuth();

  // ---------- DOM ----------
  const itemsTableBody = document.getElementById("itemsTableBody");
  const emptyState = document.getElementById("emptyState");
  const btnAdd = document.getElementById("btnAdd");

  // Modal
  const modalOverlay = document.getElementById("itemModalOverlay");
  const modalTitle = document.getElementById("itemModalTitle");
  const itemForm = document.getElementById("itemForm");
  const itemNameInput = document.getElementById("itemName");
  const optionList = document.getElementById("optionList");
  const btnAddOption = document.getElementById("btnAddOption");
  const itemPriceInput = document.getElementById("itemPrice");
  const btnItemCancel = document.getElementById("btnItemCancel");

  // 确认对话框
  const confirmOverlay = document.getElementById("confirmOverlay");
  const confirmMsg = document.getElementById("confirmMsg");
  const btnConfirmCancel = document.getElementById("btnConfirmCancel");
  const btnConfirmOk = document.getElementById("btnConfirmOk");

  // ---------- 状态 ----------
  let editingItemId = null; // null = 新增模式，否则为编辑模式
  let pendingDeleteId = null;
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
    const items = await API.getItems();
    itemsTableBody.innerHTML = "";

    if (items.length === 0) {
      emptyState.style.display = "block";
      return;
    }
    emptyState.style.display = "none";

    items.forEach((item) => {
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td>${escapeHtml(item.itemName)}</td>
        <td>${escapeHtml((item.options || []).join("、") || "-")}</td>
        <td class="price">¥${item.price.toFixed(2)}</td>
        <td class="actions">
          <button class="btn btn-outline btn-sm btn-edit" data-id="${item.itemId}">修改</button>
          <button class="btn btn-danger btn-sm btn-delete" data-id="${item.itemId}">删除</button>
        </td>
      `;
      itemsTableBody.appendChild(tr);
    });
  }

  // ---------- Modal ----------
  function openModal(title, data) {
    modalTitle.textContent = title;
    itemNameInput.value = data ? data.itemName : "";
    itemPriceInput.value = data ? data.price : "";
    editingItemId = data ? data.itemId : null;

    // 重建选项列表
    optionList.innerHTML = "";
    const options = data ? data.options || [] : [];
    options.forEach((opt) => addOptionRow(opt));
    if (options.length === 0) addOptionRow("");

    modalOverlay.classList.add("active");
  }

  function closeModal() {
    modalOverlay.classList.remove("active");
    editingItemId = null;
  }

  function addOptionRow(value) {
    const li = document.createElement("li");
    li.className = "option-row";
    li.innerHTML = `
      <input type="text" class="option-input" value="${escapeHtml(value)}" placeholder="输入选项名称" />
      <button type="button" class="btn btn-danger btn-sm btn-remove-option">删除</button>
    `;
    li.querySelector(".btn-remove-option").addEventListener("click", () => {
      li.remove();
      // 保证至少留一个空白行
      if (optionList.children.length === 0) addOptionRow("");
    });
    optionList.appendChild(li);
  }

  // ---------- 获取选项值 ----------
  function getOptionValues() {
    const inputs = optionList.querySelectorAll(".option-input");
    return Array.from(inputs)
      .map((inp) => inp.value.trim())
      .filter((v) => v !== "");
  }

  // ---------- 事件绑定 ----------
  btnAdd.addEventListener("click", () => openModal("新增商品"));

  btnAddOption.addEventListener("click", () => addOptionRow(""));

  btnItemCancel.addEventListener("click", closeModal);

  modalOverlay.addEventListener("click", (e) => {
    if (e.target === modalOverlay) closeModal();
  });

  itemForm.addEventListener("submit", async (e) => {
    e.preventDefault();

    const name = itemNameInput.value.trim();
    const options = getOptionValues();
    const price = parseFloat(itemPriceInput.value) || 0;

    if (!name) {
      showToast("请输入商品名");
      return;
    }

    const payload = { itemName: name, options, price };

    try {
      if (editingItemId) {
        await API.updateItem(editingItemId, payload);
        showToast("修改成功");
      } else {
        await API.addItem(payload);
        showToast("新增成功");
      }
      closeModal();
      await renderTable();
    } catch (err) {
      showToast(err.message || "操作失败");
    }
  });

  // 表格操作：修改 / 删除（事件委托）
  itemsTableBody.addEventListener("click", async (e) => {
    const btn = e.target.closest("button");
    if (!btn) return;

    const id = parseInt(btn.dataset.id);
    if (!id) return;

    if (btn.classList.contains("btn-edit")) {
      const items = await API.getItems();
      const item = items.find((it) => it.itemId === id);
      if (item) openModal("修改商品", item);
    }

    if (btn.classList.contains("btn-delete")) {
      const ok = await confirm("确定要删除该商品吗？\n关联的未归档订单也将被移除。");
      if (!ok) return;
      try {
        await API.deleteItem(id);
        showToast("删除成功");
        await renderTable();
      } catch (err) {
        showToast(err.message || "删除失败");
      }
    }
  });

  // ---------- 初始加载 ----------
  renderTable();
});
