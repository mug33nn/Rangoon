#include "rangoon_bof.h"

RANGOON_BOF_ENTRY
{
#if defined(__APPLE__)
	BOF_PRINT("hello from Rangoon Mach-O BOF");
#elif defined(__linux__)
	BOF_PRINT("hello from Rangoon ELF BOF");
#else
	BOF_PRINT("hello from Rangoon BOF");
#endif

	if (BOF_HAS_ARGS()) {
		BOF_PRINT(BOF_ARG_STRING());
	} else {
		BOF_PRINT("(no args)");
	}

	RANGOON_BOF_RETURN();
}
