import { VueQueryPlugin } from "@tanstack/vue-query";
import { createHead } from "@unhead/vue/client";
import { createApp } from "vue";

import "@/index.css";
import App from "@/App.vue";
import router from "@/router";

import { initRem } from "./utils/rem";

initRem();

const app = createApp(App);
const head = createHead();

app.use(router);
app.use(head);
app.use(VueQueryPlugin);
app.mount("#app");
