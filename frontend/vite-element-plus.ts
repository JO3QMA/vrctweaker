import Components from "unplugin-vue-components/vite";
import { ElementPlusResolver } from "unplugin-vue-components/resolvers";
import type { PluginOption } from "vite";

const elementPlusResolver = ElementPlusResolver({ importStyle: "css" });

export type ElementPlusPluginOptions = {
  /** When false, skip writing src/components.d.ts (Storybook). */
  emitDts?: boolean;
};

/** Element Plus on-demand component loading. */
export function elementPlusPlugins(
  options: ElementPlusPluginOptions = {},
): PluginOption[] {
  const emitDts = options.emitDts !== false;
  return [
    Components({
      resolvers: [elementPlusResolver],
      dts: emitDts ? "src/components.d.ts" : false,
    }),
  ];
}
