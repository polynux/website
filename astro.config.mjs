// @ts-check
import { defineConfig } from "astro/config";

// https://astro.build/config
export default defineConfig({
  site: "https://polynux.dev",
  output: "static",
  trailingSlash: "ignore",
  build: { format: "directory" },
  // Keep the cascade of the approved mockup: scoped selectors add no specificity.
  scopedStyleStrategy: "where",
});
