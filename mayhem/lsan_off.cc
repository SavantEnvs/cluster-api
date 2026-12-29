// Disable LeakSanitizer at build time (ASan/UBSan stay on). Linked FIRST into every fuzz binary, so its
// DWARF-3 compile unit is the first one in .debug_info (the Go archive's own CUs are DWARF 4/5).
extern "C" int __lsan_is_turned_off() { return 1; }
