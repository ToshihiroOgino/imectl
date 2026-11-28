#pragma once

#ifdef __APPLE__

#include <stddef.h>

int imeMode(void);
int imeSelect(int ja);
int imeToken(char *out, size_t n);
int imeRestore(const char *token);

#endif
