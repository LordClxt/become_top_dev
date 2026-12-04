// textlib : petite bibliothèque C historique de Relay. Ne pas modifier.
#include <stdlib.h>
#include <string.h>
#include "textlib.h"
#include "_cgo_export.h"

static int live = 0;

uint32_t tl_adler32(const unsigned char *data, size_t n) {
	uint32_t a = 1, b = 0;
	for (size_t i = 0; i < n; i++) {
		a = (a + data[i]) % 65521;
		b = (b + a) % 65521;
	}
	return (b << 16) | a;
}

char *tl_upper_dup(const char *s) {
	size_t n = strlen(s);
	char *out = malloc(n + 1);
	if (out == NULL) return NULL;
	live++;
	for (size_t i = 0; i <= n; i++) {
		char c = s[i];
		out[i] = (c >= 'a' && c <= 'z') ? (char)(c - 'a' + 'A') : c;
	}
	return out;
}

void tl_free(char *p) {
	if (p == NULL) return;
	live--;
	free(p);
}

int tl_live(void) { return live; }

int tl_each(const int32_t *values, size_t n, uintptr_t handle) {
	int calls = 0;
	for (size_t i = 0; i < n; i++) {
		calls++;
		if (!goVisit(handle, values[i])) break;
	}
	return calls;
}
