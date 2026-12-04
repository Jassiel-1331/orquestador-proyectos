import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/plus-jakarta-sans";
import "./styles/tokens.css";
import "./styles/motion.css";
import "./styles/base.css";

import { mount } from "svelte";
import App from "./App.svelte";
import { setupApi } from "./lib/api";

setupApi().then(() => mount(App, { target: document.getElementById("app")! }));
