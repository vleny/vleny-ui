// Package vlenyui is the Vleny interface kit: the design tokens every Vleny
// application shares and the primitives drawn from them.
//
// The kit is a thin layer over MyGo (github.com/egoist/mygo/ui). It does not
// reimplement MyGo's widgets; it fixes the choices a Vleny program should not
// make differently: the dark token set, the type and spacing scale, the page
// frame, the read-only tables, the message bar, the icon set and the window
// bands. MyGo owns behaviour and accessibility; the kit owns the skin.
//
// The kit depends on MyGo only. It must never import a domain, store or
// application package (enforced by dependency_test.go, L-006): a page, a
// navigation structure and a piece of business state belong to one program,
// while the skin and the small components below are what keep a series of
// programs looking like one product.
//
// Applications consume this module at a tagged version and adapt themselves to
// it (L-001). They may keep a local alias file for short names, but the values,
// the drawing and the API belong here.
package vlenyui
