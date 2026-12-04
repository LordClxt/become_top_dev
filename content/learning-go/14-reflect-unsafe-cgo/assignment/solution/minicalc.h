// minicalc : petite bibliothèque C de calcul, dans l'esprit du mini_calc
// du livre. Ne pas modifier.
#ifndef MINICALC_H
#define MINICALC_H

#include <stddef.h>

#define MC_OK 0
#define MC_UNKNOWN_OP 1
#define MC_DIV_BY_ZERO 2

// Calcule a op b (op : '+', '-', '*' ou '/') et l'écrit dans *out.
// Renvoie MC_OK, MC_UNKNOWN_OP ou MC_DIV_BY_ZERO ; *out n'est écrit qu'en cas de succès.
int mc_apply(char op, double a, double b, double *out);

// Somme des n valeurs de xs (0 si n vaut 0).
double mc_sum(const double *xs, size_t n);

#endif
