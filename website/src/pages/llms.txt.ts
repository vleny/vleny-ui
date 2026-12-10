import type { APIRoute } from "astro";
import pkg from "../../package.json";
import { families } from "../data/families";
import { docsByFamily } from "../lib/docs";

// Generated at build time, so a new component is one content file away from
// this index instead of another hand-synced list.
export const GET: APIRoute = async () => {
  const groups = await docsByFamily();
  const components = families
    .map((family) => {
      const list = groups.get(family.slug) ?? [];
      // Each line is a concept page and the entries it covers, so a model can
      // map a symbol to the page that documents it.
      const pages = list
        .map((doc) => {
          const extra = doc.data.entries.filter((entry) => entry !== doc.data.title).join("、");
          const head = `[${doc.data.title}](https://ui.vleny.com/components/${family.slug}/${doc.id.split("/").slice(1).join("/")}/)`;
          return extra === "" ? head : `${head}（${extra}）`;
        })
        .join("；");
      return `- ${family.name}：${pages}。`;
    })
    .join("\n");

  const text = `# Vleny UI

> Vleny UI 是基于 MyGo 的 Go 桌面界面库：暗色与亮色设计令牌、窗口骨架、常用控件与内嵌 Lucide 图标。页面、导航结构与业务状态由调用方管理，模块的直接依赖只有 MyGo。站内文档覆盖每个导出的用途、签名、Go 示例、零值含义、键盘与无障碍行为及已知限制。

模块 \`github.com/vleny/vleny-ui\`；控件包 \`github.com/vleny/vleny-ui/ui\`（包名 \`vlenyui\`）；主题包 \`github.com/vleny/vleny-ui/theme\`。当前版本 \`v${pkg.version}\`，需要 Go 1.27.3+ 与 MyGo v1.0.0-beta.10.0.20261210123611-a01073929e63。

## 组件文档

先从 [组件目录](https://ui.vleny.com/components/) 按家族定位，再读家族概览或某个概念的独立页面（\`/components/<family>/<id>/\`）。一个概念页覆盖一个控件连同它的兄弟形态与薄封装，带示例、签名、参数与行为说明：

${components}

## API 约定

- 视图函数是 \`func()\`，只在窗口打开时运行一次；之后由信号绑定更新。构造器挂到调用当下的隐式父元素栈，不接收 \`*ui.Context\`；窗口服务用 \`ui.Current()\`。
- 可变值用 \`*ui.Signal\`，切片与 map 用 \`ui.NewSignalFunc\`；单选 / 多选集合用 \`*ui.Signal[K]\` / \`*ui.Set[K]\`。两个以上字段用 \`Props\`；可选回调接受 \`nil\`。
- 零值可用：零宽、零高、空字符串表示「按默认」或「不画」。
- 只有编程错误（缺失图标名、nil 的信号、nil 的分栏尺寸指针等）会 panic；用户输入不会。
- 构造器返回 MyGo 的元素类型（\`ui.Element\`、\`*ui.TextInputElement\`、\`*ui.ListElement[T,K]\` 等）；是否需要报告「是否绘制」时用 \`bool\`。
- 取色与圆角用 \`theme.Of()\`；DIP 度量与字号阶梯用 \`ui\` 包令牌；样式用 \`style\` 包属性，颜色只用 \`style.RGB\`/\`RGBA\`/\`Hex\`，不要写裸值。
- MyGo 负责行为、键盘与无障碍；本库负责皮肤与令牌。

## 页面

- [首页](https://ui.vleny.com/)：定位、设计立场、能力家族、设计令牌、库与程序的边界、快速开始。
- [组件目录](https://ui.vleny.com/components/)：${families.length} 张家族卡（场景与入口）加全部概念页清单。

## 事实

- 纯 Go：不使用 WebView、JavaScript 或 Python。
- 依赖边界：只允许标准库、\`github.com/egoist/mygo\` 与本模块，不引入第三方包。
- 令牌唯一来源：\`theme.Tokens\` 管颜色、字号基数与圆角；\`ui\` 包常量管 DIP 度量与字号阶梯；动效时长与曲线也是库里的常量。
- 外壳不提供页面、信息架构、导航结构、菜单项、业务状态或产品文案。
- 图标：217 个内嵌 Lucide SVG；\`Icon("name")\` 按去扩展名的文件名取用，缺失即 panic；\`IconNames()\` 列出全集。
- 主题：\`ui.Current().SetTheme(vui.Theme())\` 用暗色，\`vui.LightTheme()\` 用亮色；两个返回值都是共享指针，不得修改。

## 文档

- [API 文档](https://pkg.go.dev/github.com/vleny/vleny-ui/ui)：站内文档的补充，用于逐字核对签名。
- [在线体验](https://ui-gallery.vleny.com)：编译成 WebAssembly 的组件画廊，在浏览器里直接操作全部常用控件。
`;

  return new Response(text, {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
