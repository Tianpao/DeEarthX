import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import Antd from "antdv-next";
import "./layers.css";
import "./tailwind.css";
import router from "./utils/router";
import i18n from "./utils/i18n";

const app = createApp(App);
const pinia = createPinia();

app.use(pinia)
app.use(router)
app.use(Antd)
app.use(i18n)
app.mount("#app");
