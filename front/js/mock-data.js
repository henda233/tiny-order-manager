// Mock 模拟数据
// 当 USE_MOCK === true 时，api.js 使用此数据替代真实请求

const MockData = (() => {
  // ---------- 商品 ----------
  let items = [
    {
      itemId: 1,
      itemName: "鸡蛋灌饼",
      options: ["微辣", "中辣", "特辣", "不要葱", "不要豆芽"],
      price: 6.0,
    },
    {
      itemId: 2,
      itemName: "豆浆",
      options: ["无糖", "半糖", "全糖", "加冰"],
      price: 3.0,
    },
    {
      itemId: 3,
      itemName: "煎饼果子",
      options: ["加鸡蛋", "加火腿", "加肉松", "微辣", "不要香菜"],
      price: 8.0,
    },
  ];
  let nextItemId = 4;

  // ---------- 订单 ----------
  let orders = [
    {
      orderId: 1,
      itemId: 1,
      orderNum: 1,
      orderOptions: [true, false, false, true, false],
      notice: "少放油",
      orderTime: "2025-01-15 08:30:00",
      editTime: "2025-01-15 08:30:00",
      archive: false,
    },
    {
      orderId: 2,
      itemId: 2,
      orderNum: 2,
      orderOptions: [false, true, false, false],
      notice: "",
      orderTime: "2025-01-15 08:32:00",
      editTime: "2025-01-15 08:32:00",
      archive: false,
    },
    {
      orderId: 3,
      itemId: 3,
      orderNum: 3,
      orderOptions: [true, true, false, false, true],
      notice: "",
      orderTime: "2025-01-15 08:35:00",
      editTime: "2025-01-15 08:40:00",
      archive: false,
    },
    {
      orderId: 4,
      itemId: 1,
      orderNum: 4,
      orderOptions: [false, true, false, false, true],
      notice: "多放葱",
      orderTime: "2025-01-15 08:36:00",
      editTime: "2025-01-15 08:36:00",
      archive: true,
    },
  ];
  let nextOrderId = 5;
  let currentOrderNum = 4; // 下一个订单号（已归档的不占号）

  // ---------- 辅助：时间戳 ----------
  function now() {
    const d = new Date();
    const pad = (n) => String(n).padStart(2, "0");
    return (
      d.getFullYear() +
      "-" +
      pad(d.getMonth() + 1) +
      "-" +
      pad(d.getDate()) +
      " " +
      pad(d.getHours()) +
      ":" +
      pad(d.getMinutes()) +
      ":" +
      pad(d.getSeconds())
    );
  }

  // ---------- 商品 API ----------
  function getItems() {
    // 返回深拷贝，避免外部修改污染内部状态
    return JSON.parse(JSON.stringify(items));
  }

  function addItem(data) {
    const item = {
      itemId: nextItemId++,
      itemName: data.itemName,
      options: data.options || [],
      price: data.price || 0,
    };
    items.push(item);
    return item;
  }

  function updateItem(id, data) {
    const idx = items.findIndex((it) => it.itemId === id);
    if (idx === -1) return null;
    items[idx] = {
      ...items[idx],
      itemName: data.itemName ?? items[idx].itemName,
      options: data.options ?? items[idx].options,
      price: data.price ?? items[idx].price,
    };
    return items[idx];
  }

  function deleteItem(id) {
    const idx = items.findIndex((it) => it.itemId === id);
    if (idx === -1) return false;
    // 同时删除关联的未归档订单
    orders = orders.filter((o) => !(o.itemId === id && !o.archive));
    items.splice(idx, 1);
    return true;
  }

  // ---------- 订单 API ----------
  function getOrders(archived) {
    return JSON.parse(
      JSON.stringify(orders.filter((o) => o.archive === archived))
    );
  }

  function addOrder(data) {
    const ts = now();
    const num = ++currentOrderNum;
    const order = {
      orderId: nextOrderId++,
      itemId: data.itemId,
      orderNum: num,
      orderOptions: data.orderOptions || [],
      notice: data.notice || "",
      orderTime: ts,
      editTime: ts,
      archive: false,
    };
    orders.push(order);
    return order;
  }

  function updateOrder(id, data) {
    const idx = orders.findIndex((o) => o.orderId === id);
    if (idx === -1) return null;
    orders[idx] = {
      ...orders[idx],
      itemId: data.itemId ?? orders[idx].itemId,
      orderOptions: data.orderOptions ?? orders[idx].orderOptions,
      notice: data.notice ?? orders[idx].notice,
      editTime: now(),
    };
    return orders[idx];
  }

  function deleteOrder(id) {
    const idx = orders.findIndex((o) => o.orderId === id);
    if (idx === -1) return false;
    orders.splice(idx, 1);
    return true;
  }

  function archiveOrder(id) {
    const idx = orders.findIndex((o) => o.orderId === id);
    if (idx === -1) return null;
    orders[idx].archive = true;
    return orders[idx];
  }

  function unarchiveOrder(id) {
    const idx = orders.findIndex((o) => o.orderId === id);
    if (idx === -1) return null;
    orders[idx].archive = false;
    return orders[idx];
  }

  function resetOrderNum() {
    currentOrderNum = 0;
  }

  // ---------- 商品名查找 ----------
  function getItemName(itemId) {
    const it = items.find((i) => i.itemId === itemId);
    return it ? it.itemName : "未知商品";
  }

  function getItemOptions(itemId) {
    const it = items.find((i) => i.itemId === itemId);
    return it ? it.options : [];
  }

  function getItemPrice(itemId) {
    const it = items.find((i) => i.itemId === itemId);
    return it ? it.price : 0;
  }

  return {
    getItems,
    addItem,
    updateItem,
    deleteItem,
    getOrders,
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
