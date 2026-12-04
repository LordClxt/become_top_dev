// minicalc : petite bibliothèque C de calcul. Ne pas modifier.
#include "minicalc.h"

int mc_apply(char op, double a, double b, double *out) {
	switch (op) {
	case '+': *out = a + b; return MC_OK;
	case '-': *out = a - b; return MC_OK;
	case '*': *out = a * b; return MC_OK;
	case '/':
		if (b == 0) return MC_DIV_BY_ZERO;
		*out = a / b;
		return MC_OK;
	}
	return MC_UNKNOWN_OP;
}

double mc_sum(const double *xs, size_t n) {
	double s = 0;
	for (size_t i = 0; i < n; i++) s += xs[i];
	return s;
}
