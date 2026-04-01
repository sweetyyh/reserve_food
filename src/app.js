const DELIVERY_FEE = 6;
const ALL_CATEGORY = "__all__";

const CATEGORY_META = {
  [ALL_CATEGORY]: { icon: "\ud83c\udf7d", label: "\u5168\u90e8" },
  "\u62db\u724c\u70ed\u83dc": { icon: "\ud83c\udf5b", label: "\u70ed\u83dc" },
  "\u8f7b\u98df\u5c0f\u5403": { icon: "\ud83c\udf57", label: "\u5c0f\u5403" },
  "\u852c\u98df\u7cfb\u5217": { icon: "\ud83e\udd57", label: "\u852c\u98df" },
  "\u996e\u54c1": { icon: "\ud83e\uddc3", label: "\u996e\u54c1" },
};

const RESTAURANTS = [
  {
    name: "\u665a\u9910\u642d\u914d",
    text: "\u70ed\u83dc + \u5c0f\u5403 + \u996e\u54c1\u7684\u4eba\u6c14\u7ec4\u5408\uff0c\u9002\u5408 1-2 \u4eba\u5206\u4eab\u3002",
    rating: "4.9 \u597d\u8bc4",
    time: "18 \u5206\u949f",
  },
  {
    name: "\u8f7b\u8d1f\u62c5\u5348\u9910",
    text: "\u852c\u98df\u6c99\u62c9\u548c\u6c14\u6ce1\u8336\u642d\u914d\uff0c\u53e3\u5473\u6e05\u723d\u4e0d\u8140\u3002",
    rating: "4.8 \u63a8\u8350",
    time: "12 \u5206\u949f",
  },
  {
    name: "\u8ffd\u5267\u5c0f\u98df",
    text: "\u67da\u9999\u70b8\u9e21\u5757\u914d\u6d77\u76d0\u85af\u89d2\uff0c\u9002\u5408\u4e0b\u5348\u8336\u548c\u591c\u5bb5\u3002",
    rating: "4.7 \u4eba\u6c14",
    time: "10 \u5206\u949f",
  },
];

const { createApp } = Vue;

createApp({
  data() {
    return {
      menu: [],
      activeCategory: ALL_CATEGORY,
      search: "",
      cart: {},
      deliveryFee: DELIVERY_FEE,
      tableNumber: "",
      orderNote: "",
      orderResult: "",
      loadError: "",
      restaurants: RESTAURANTS,
    };
  },

  computed: {
    featuredItem() {
      return this.menu.find((item) => item.featured) || this.menu[0] || null;
    },

    categories() {
      const base = [{ key: ALL_CATEGORY, icon: CATEGORY_META[ALL_CATEGORY].icon, label: CATEGORY_META[ALL_CATEGORY].label }];
      const dynamic = [...new Set(this.menu.map((item) => item.category))].map((category) => {
        const meta = CATEGORY_META[category] || { icon: "\ud83c\udf7d", label: category };
        return { key: category, icon: meta.icon, label: meta.label };
      });
      return [...base, ...dynamic];
    },

    visibleMenu() {
      const query = this.search.trim().toLowerCase();
      return this.menu.filter((item) => {
        const matchedCategory = this.activeCategory === ALL_CATEGORY || item.category === this.activeCategory;
        const matchedSearch = !query || `${item.name} ${item.category} ${item.tag}`.toLowerCase().includes(query);
        return matchedCategory && matchedSearch;
      });
    },

    cartEntries() {
      return Object.entries(this.cart)
        .map(([id, quantity]) => {
          const item = this.menu.find((menuItem) => menuItem.id === id);
          if (!item) {
            return null;
          }
          return {
            ...item,
            quantity,
          };
        })
        .filter(Boolean);
    },

    totalCount() {
      return this.cartEntries.reduce((sum, item) => sum + item.quantity, 0);
    },

    subtotal() {
      return this.cartEntries.reduce((sum, item) => sum + item.price * item.quantity, 0);
    },

    cartTotal() {
      return this.subtotal + this.deliveryFee;
    },
  },

  methods: {
    formatPrice(price) {
      return `\u00A5${Number(price).toFixed(0)}`;
    },

    addToCart(id) {
      const current = this.cart[id] || 0;
      this.cart = { ...this.cart, [id]: current + 1 };
    },

    updateCartItem(id, delta) {
      const next = (this.cart[id] || 0) + delta;
      const nextCart = { ...this.cart };
      if (next <= 0) {
        delete nextCart[id];
      } else {
        nextCart[id] = next;
      }
      this.cart = nextCart;
    },

    clearCart() {
      this.cart = {};
    },

    submitOrder() {
      if (!this.cartEntries.length) {
        this.orderResult = "\u63d0\u4ea4\u5931\u8d25\uff1a\u8d2d\u7269\u8f66\u4e3a\u7a7a\u3002";
        return;
      }

      const orderNumber = `SN${Date.now().toString().slice(-6)}`;
      this.orderResult =
        `\u8ba2\u5355\u5df2\u6a21\u62df\u63d0\u4ea4\u3002\u8ba2\u5355\u53f7 ${orderNumber}\uff0c\u53d6\u9910\u4fe1\u606f\uff1a${this.tableNumber}\uff0c\u5171 ${this.cartEntries.length} \u79cd\u83dc\u54c1\u3002`;

      console.log("mock order", {
        orderNumber,
        tableNumber: this.tableNumber,
        orderNote: this.orderNote,
        items: this.cartEntries.map((item) => ({
          id: item.id,
          name: item.name,
          quantity: item.quantity,
        })),
      });

      this.cart = {};
      this.tableNumber = "";
      this.orderNote = "";
    },

    restaurantBackground(index) {
      const backgrounds = [
        "radial-gradient(circle at 22% 28%, rgba(255, 217, 140, 0.86), transparent 24%), radial-gradient(circle at 78% 38%, rgba(130, 224, 156, 0.82), transparent 26%), linear-gradient(135deg, #ffe9bd, #ffd6af 48%, #fff3dc)",
        "radial-gradient(circle at 18% 24%, rgba(152, 227, 173, 0.86), transparent 24%), radial-gradient(circle at 72% 34%, rgba(255, 209, 101, 0.84), transparent 26%), linear-gradient(135deg, #dcfff1, #fff0cc 52%, #fff9ee)",
        "radial-gradient(circle at 24% 24%, rgba(255, 183, 138, 0.84), transparent 24%), radial-gradient(circle at 74% 36%, rgba(170, 193, 255, 0.78), transparent 26%), linear-gradient(135deg, #ffe0c9, #ffd8f0 45%, #fff7f1)",
      ];
      return backgrounds[index % backgrounds.length];
    },
  },

  async mounted() {
    try {
      const response = await fetch("/data/menu.json");
      if (!response.ok) {
        throw new Error(`load menu failed: ${response.status}`);
      }

      const data = await response.json();
      this.menu = data.menu || [];
    } catch (error) {
      this.loadError = error.message;
    }
  },
}).mount("#app");
