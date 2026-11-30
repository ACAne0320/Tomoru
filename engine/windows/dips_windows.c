#include <windows.h>
#include <shellscalingapi.h>

#include "engine_windows.h"

static int scaled(int v, int num, int den) {
	long long a = 2LL * v * num + den, b = 2LL * den, q = a / b;
	return (int)(a % b != 0 && a < 0 ? q - 1 : q);
}

static UINT dpiOf(HMONITOR m) {
	UINT dx = 0, dy = 0;
	return SUCCEEDED(GetDpiForMonitor(m, MDT_EFFECTIVE_DPI, &dx, &dy)) && dx ? dx : 96;
}

static BOOL CALLBACK smallest(HMONITOR m, HDC dc, LPRECT r, LPARAM lp) {
	UINT *least = (UINT *)lp, dpi = dpiOf(m);
	if (!*least || dpi < *least) *least = dpi;
	return TRUE;
}

void tc_to_dips(int *x, int *y, int *w, int *h) {
	RECT r = {*x, *y, *x + max(*w, 1), *y + max(*h, 1)};
	HMONITOR m = MonitorFromRect(&r, MONITOR_DEFAULTTONEAREST);
	MONITORINFO info = {.cbSize = sizeof info};
	UINT least = 0, dpi = dpiOf(m);
	if (!GetMonitorInfoW(m, &info)) return;
	EnumDisplayMonitors(NULL, NULL, smallest, (LPARAM)&least);
	if (!least) least = dpi;
	int ox = info.rcMonitor.left, oy = info.rcMonitor.top;
	*x = scaled(ox, 96, least) + scaled(*x - ox, 96, dpi);
	*y = scaled(oy, 96, least) + scaled(*y - oy, 96, dpi);
	*w = scaled(*w, 96, dpi);
	*h = scaled(*h, 96, dpi);
}
