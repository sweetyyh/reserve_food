<script setup>
import { computed, onMounted, ref, watch } from "vue";

const DELIVERY_FEE = 6;
const ALL_CATEGORY = "__all__";

const CATEGORY_META = {
  [ALL_CATEGORY]: { icon: "🍔", label: "全部" },
  招牌热菜: { icon: "🍛", label: "热菜" },
  轻食小吃: { icon: "🍟", label: "小吃" },
  蔬食系列: { icon: "🥗", label: "蔬食" },
  饮品: { icon: "🥤", label: "饮品" },
  主食: { icon: "🍚", label: "主食" },
};

const restaurants = [
  {
    name: "晚餐搭配",
    text: "热菜、小吃和饮品的人气组合，适合 1-2 人分享。",
    rating: "4.9 好评",
    time: "18 分钟",
  },
  {
    name: "轻负担午餐",
    text: "蔬食沙拉和气泡茶搭配，口味清爽不腻。",
    rating: "4.8 推荐",
    time: "12 分钟",
  },
  {
    name: "追剧小食",
    text: "椒香炸鸡块配海盐薯角，适合下午茶和夜宵。",
    rating: "4.7 人气",
    time: "10 分钟",
  },
];

const menu = ref([]);
const activeCategory = ref(ALL_CATEGORY);
const search = ref("");
const cart = ref({});
const orderType = ref("pickup");
const tableNumber = ref("布布");
const orderNote = ref("");
const orderResult = ref("");
const loadError = ref("");
const isSubmitting = ref(false);

const featuredItem = computed(() => menu.value.find((item) => item.featured) || menu.value[0] || null);

const categories = computed(() => {
  const base = [{ key: ALL_CATEGORY, icon: CATEGORY_META[ALL_CATEGORY].icon, label: CATEGORY_META[ALL_CATEGORY].label }];
  const dynamic = [...new Set(menu.value.map((item) => item.category))].map((category) => {
    const meta = CATEGORY_META[category] || { icon: "🍔", label: category };
    return { key: category, icon: meta.icon, label: meta.label };
  });
  return [...base, ...dynamic];
});

const visibleMenu = computed(() => {
  const query = search.value.trim().toLowerCase();
  return menu.value.filter((item) => {
    const matchedCategory = activeCategory.value === ALL_CATEGORY || item.category === activeCategory.value;
    const matchedSearch = !query || `${item.name} ${item.category} ${item.tag}`.toLowerCase().includes(query);
    return matchedCategory && matchedSearch;
  });
});

const cartEntries = computed(() =>
  Object.entries(cart.value)
    .map(([id, quantity]) => {
      const item = menu.value.find((menuItem) => menuItem.id === id);
      return item ? { ...item, quantity } : null;
    })
    .filter(Boolean),
);

const totalCount = computed(() => cartEntries.value.reduce((sum, item) => sum + item.quantity, 0));
const subtotal = computed(() => cartEntries.value.reduce((sum, item) => sum + item.price * item.quantity, 0));
const deliveryFee = computed(() => (orderType.value === "delivery" ? DELIVERY_FEE : 0));
const cartTotal = computed(() => subtotal.value + deliveryFee.value);
const fulfillmentLabel = computed(() => (orderType.value === "delivery" ? "收货信息" : "取餐人"));
const fulfillmentPlaceholder = computed(() =>
  orderType.value === "delivery" ? "例如：1号楼 302 室，张三，13800000000" : "例如：张三"
);
const fulfillmentSummary = computed(() => (orderType.value === "delivery" ? "外卖" : "自提"));

watch(
  orderType,
  (nextType) => {
    if (nextType === "pickup") {
      if (!["布布", "一二"].includes(tableNumber.value)) {
        tableNumber.value = "布布";
      }
      return;
    }

    if (["布布", "一二"].includes(tableNumber.value)) {
      tableNumber.value = "";
    }
  },
  { immediate: true },
);

function formatPrice(price) {
  return `¥${Number(price).toFixed(0)}`;
}

function addToCart(id) {
  const current = cart.value[id] || 0;
  cart.value = { ...cart.value, [id]: current + 1 };
}

function updateCartItem(id, delta) {
  const next = (cart.value[id] || 0) + delta;
  const nextCart = { ...cart.value };
  if (next <= 0) {
    delete nextCart[id];
  } else {
    nextCart[id] = next;
  }
  cart.value = nextCart;
}

function clearCart() {
  cart.value = {};
}

async function submitOrder() {
  if (!cartEntries.value.length) {
    orderResult.value = "提交失败：购物车为空。";
    return;
  }

  isSubmitting.value = true;
  orderResult.value = "";

  try {
    const response = await fetch("/api/v1/orders", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        orderType: orderType.value,
        tableNumber: tableNumber.value,
        orderNote: orderNote.value,
        items: cartEntries.value.map((item) => ({
          id: item.id,
          name: item.name,
          quantity: item.quantity,
        })),
      }),
    });

    const result = await response.json();

    if (!response.ok) {
      throw new Error(result.message || "下单失败，请稍后重试。");
    }

    orderResult.value = result.message;
    cart.value = {};
    tableNumber.value = orderType.value === "pickup" ? "布布" : "";
    orderNote.value = "";
  } catch (error) {
    orderResult.value = error instanceof Error ? error.message : "下单失败，请稍后重试。";
  } finally {
    isSubmitting.value = false;
  }
}

function restaurantBackground(index) {
  const backgrounds = [
    "radial-gradient(circle at 22% 28%, rgba(255, 217, 140, 0.86), transparent 24%), radial-gradient(circle at 78% 38%, rgba(130, 224, 156, 0.82), transparent 26%), linear-gradient(135deg, #ffe9bd, #ffd6af 48%, #fff3dc)",
    "radial-gradient(circle at 18% 24%, rgba(152, 227, 173, 0.86), transparent 24%), radial-gradient(circle at 72% 34%, rgba(255, 209, 101, 0.84), transparent 26%), linear-gradient(135deg, #dcfff1, #fff0cc 52%, #fff9ee)",
    "radial-gradient(circle at 24% 24%, rgba(255, 183, 138, 0.84), transparent 24%), radial-gradient(circle at 74% 36%, rgba(170, 193, 255, 0.78), transparent 26%), linear-gradient(135deg, #ffe0c9, #ffd8f0 45%, #fff7f1)",
  ];
  return backgrounds[index % backgrounds.length];
}

onMounted(async () => {
  try {
    const response = await fetch("/api/v1/menu");
    if (!response.ok) {
      throw new Error(`load menu failed: ${response.status}`);
    }

    const data = await response.json();
    menu.value = data.menu || [];
  } catch (error) {
    loadError.value = error.message;
  }
});
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar">
      <div class="brand-mark">S</div>
      <nav class="side-nav">
        <button class="nav-dot active" type="button" aria-label="首页">H</button>
        <button class="nav-dot" type="button" aria-label="菜单">M</button>
        <button class="nav-dot" type="button" aria-label="收藏">F</button>
        <button class="nav-dot" type="button" aria-label="订单">O</button>
      </nav>
      <div class="side-foot">+</div>
    </aside>

    <main class="main-panel">
      <section class="content-panel">
        <header class="topbar">
          <label class="search-box" for="search-input">
            <span class="search-icon">⌕</span>
            <input id="search-input" v-model.trim="search" type="search" placeholder="搜索菜品、分类、标签" />
          </label>
          <div class="topbar-actions">
            <button class="icon-btn" type="button" aria-label="通知">N</button>
            <button class="avatar-chip" type="button">
              <span class="avatar-badge">林</span>
              <span>
                <strong>欢迎回来</strong>
                <small>用餐时段</small>
              </span>
            </button>
          </div>
        </header>

        <section class="hero-banner">
          <div class="hero-copy">
            <p class="eyebrow">VUE 3 WEB ORDER</p>
            <h1>猪头糯米在线点餐</h1>
            <p class="hero-text">本地 JSON 驱动的 Vue 点餐页面，支持分类筛选、搜索、购物车和模拟下单。</p>
            <div class="hero-pills">
              <span>营业中 00:00 - 24:00</span>
              <span>布布厨师预计 15 分钟</span>
            </div>
          </div>
          <div class="hero-feature">
            <p class="hero-feature-label">今日招牌</p>
            <h2>{{ featuredItem ? featuredItem.name : "加载中" }}</h2>
            <p>{{ featuredItem ? featuredItem.description : "正在读取菜单数据" }}</p>
          </div>
        </section>

        <section class="category-strip">
          <div class="section-head">
            <div>
              <p class="section-kicker">分类</p>
              <h2>快速选择</h2>
            </div>
          </div>
          <div class="category-list">
            <button
              v-for="category in categories"
              :key="category.key"
              type="button"
              class="category-chip"
              :class="{ active: category.key === activeCategory }"
              @click="activeCategory = category.key"
            >
              <strong>{{ category.icon }}</strong>
              <span>{{ category.label }}</span>
            </button>
          </div>
        </section>

        <section class="offer-section">
          <div class="section-head">
            <div>
              <p class="section-kicker">精选菜品</p>
              <h2>热销推荐</h2>
            </div>
            <span class="section-link">{{ visibleMenu.length }} 道菜</span>
          </div>

          <div v-if="loadError" class="empty-state">
            <p>菜单加载失败</p>
            <span>{{ loadError }}</span>
          </div>
          <div v-else-if="!visibleMenu.length" class="empty-state">
            <p>没有匹配的菜品</p>
            <span>试试其他关键字或切换分类。</span>
          </div>
          <div v-else class="offer-grid">
            <article v-for="item in visibleMenu" :key="item.id" class="offer-card">
              <div class="offer-icon">{{ item.icon || "🍔" }}</div>
              <p class="offer-category">{{ item.category }}</p>
              <h3 class="offer-name">{{ item.name }}</h3>
              <p class="offer-desc">{{ item.description }}</p>
              <div class="offer-meta">
                <span class="offer-rating">{{ item.rating || "4.8" }} ★</span>
                <span class="offer-tag">{{ item.tag }}</span>
              </div>
              <div class="offer-footer">
                <strong class="offer-price">{{ formatPrice(item.price) }}</strong>
                <button class="add-btn" type="button" @click="addToCart(item.id)">加入</button>
              </div>
            </article>
          </div>
        </section>

        <section class="restaurant-section">
          <div class="section-head">
            <div>
              <p class="section-kicker">猜你喜欢</p>
              <h2>推荐搭配</h2>
            </div>
            <span class="section-link">实时更新</span>
          </div>
          <div class="restaurant-grid">
            <article v-for="(restaurant, index) in restaurants" :key="restaurant.name" class="restaurant-card">
              <div class="restaurant-cover" :style="{ background: restaurantBackground(index) }"></div>
              <div class="restaurant-body">
                <h3>{{ restaurant.name }}</h3>
                <p class="restaurant-text">{{ restaurant.text }}</p>
                <div class="restaurant-meta">
                  <span class="restaurant-rating">{{ restaurant.rating }}</span>
                  <span class="restaurant-time">{{ restaurant.time }}</span>
                </div>
              </div>
            </article>
          </div>
        </section>
      </section>

      <aside class="order-panel">
        <div class="profile-card">
          <div class="profile-head">
            <span class="avatar-badge large">餐</span>
            <div>
              <strong>我的订单</strong>
              <p>自提 / 外卖</p>
            </div>
          </div>
        </div>

        <div class="cart-card">
          <div class="cart-card-head">
            <h3>已选菜品</h3>
            <button class="ghost-btn" type="button" @click="clearCart">清空</button>
          </div>
          <div class="cart-list">
            <div v-if="!cartEntries.length" class="empty-state">
              <p>购物车还是空的</p>
              <span>从左侧挑选你想吃的菜品吧。</span>
            </div>
            <div v-for="entry in cartEntries" :key="entry.id" class="cart-item">
              <div class="cart-item-main">
                <div class="cart-item-icon">{{ entry.icon || "🍔" }}</div>
                <div>
                  <h4 class="cart-item-name">{{ entry.name }}</h4>
                  <p class="cart-item-price">{{ formatPrice(entry.price) }} x {{ entry.quantity }}</p>
                </div>
              </div>
              <div class="cart-item-actions">
                <button class="qty-btn" type="button" @click="updateCartItem(entry.id, -1)">-</button>
                <span class="cart-item-qty">{{ entry.quantity }}</span>
                <button class="qty-btn" type="button" @click="updateCartItem(entry.id, 1)">+</button>
              </div>
            </div>
          </div>
        </div>

        <div class="summary-card">
          <div class="summary-row">
            <span>菜品数量</span>
            <strong>{{ totalCount }}</strong>
          </div>
          <div class="summary-row">
            <span>配送费</span>
            <strong>{{ formatPrice(deliveryFee) }}</strong>
          </div>
          <div class="summary-row total">
            <span>合计</span>
            <strong>{{ formatPrice(cartTotal) }}</strong>
          </div>
        </div>

        <form class="checkout-card" @submit.prevent="submitOrder">
          <label>
            <span>配送方式</span>
            <select class="form-select" v-model="orderType">
              <option value="pickup">自提</option>
              <option value="delivery">外卖</option>
            </select>
          </label>
          <label>
            <span>{{ fulfillmentLabel }}</span>
            <select v-if="orderType === 'pickup'" class="form-select" v-model="tableNumber">
              <option value="布布">布布</option>
              <option value="一二">一二</option>
            </select>
            <input v-else v-model.trim="tableNumber" :placeholder="fulfillmentPlaceholder" required type="text" />
          </label>
          <label>
            <span>备注</span>
            <textarea v-model.trim="orderNote" placeholder="不辣椒、不香菜、尽快出餐"></textarea>
          </label>
          <button class="checkout-btn" :disabled="isSubmitting" type="submit">
            {{ isSubmitting ? "提交中..." : "去结算" }}
          </button>
        </form>

        <div v-if="orderResult" class="order-result">{{ orderResult }}</div>
      </aside>
    </main>
  </div>
</template>
