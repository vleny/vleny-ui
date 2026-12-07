// Package vlenyui is the Vleny interface kit: the design tokens every Vleny
// application shares, the primitives drawn from them and the composed
// surfaces built on top.
//
// The kit is a thin layer over MyGo (github.com/egoist/mygo/ui). It does not
// reimplement MyGo's widgets; it fixes the choices a Vleny program should not
// make differently: the dark token set, the type and spacing scale, the page
// frame and the controls drawn from it, the read-only tables, the message bar,
// the icon set and the window bands. Beyond the primitives and the skin it
// carries the composed surfaces a program would otherwise rebuild, such as the
// dock layout and the node editor. MyGo owns behaviour and accessibility; the
// kit owns the look and the composition.
//
// The kit depends on MyGo only. It must never import a domain, store or
// application package (enforced by internal/repo): a page, a navigation
// structure and a piece of business state belong to one program, while the
// shared components are what keep a series of programs looking like one
// product.
//
// Applications consume this module at a tagged version and adapt themselves to
// it. They may keep a local alias file for short names, but the values,
// the drawing and the API belong here.
package vlenyui
