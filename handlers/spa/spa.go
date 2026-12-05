package spa

import "go.laravel.com/web"

// Show serves the single-page app shell; routing happens in the browser.
func Show(r *web.Request) *web.Response {
	return web.View("app", nil)
}
