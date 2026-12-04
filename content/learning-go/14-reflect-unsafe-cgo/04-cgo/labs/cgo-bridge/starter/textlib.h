// textlib : petite bibliothèque C historique de Relay. Ne pas modifier.
#ifndef TEXTLIB_H
#define TEXTLIB_H

#include <stddef.h>
#include <stdint.h>

// Somme de contrôle Adler-32 des n octets de data (n peut valoir 0).
uint32_t tl_adler32(const unsigned char *data, size_t n);

// Renvoie une copie de s en majuscules ASCII, allouée par textlib.
// L'appelant doit la libérer avec tl_free, et seulement avec tl_free.
char *tl_upper_dup(const char *s);
void tl_free(char *p);

// Nombre de blocs alloués par textlib et pas encore libérés.
int tl_live(void);

// Appelle goVisit(handle, values[i]) pour chaque valeur, dans l'ordre,
// et s'arrête dès que goVisit renvoie 0. Renvoie le nombre d'appels.
int tl_each(const int32_t *values, size_t n, uintptr_t handle);

#endif
