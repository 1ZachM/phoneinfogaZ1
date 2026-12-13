import Vue from "vue";
import { BootstrapVue, IconsPlugin } from "bootstrap-vue";

import App from "./App.vue";
import router from "./router";
import store from "./store";
import "./assets/themes.css";
import { applyStoredAppearance } from "./utils/appearance";

Vue.config.productionTip = false;

// Apply saved theme, accent color, font, and boldness before mount
applyStoredAppearance();

// Install BootstrapVue
Vue.use(BootstrapVue);
// Optionally install the BootstrapVue icon components plugin
Vue.use(IconsPlugin);

new Vue({
  router,
  store,
  render: (h) => h(App),
}).$mount("#app");
