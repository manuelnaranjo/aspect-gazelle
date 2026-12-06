package perl

//typedef struct TSLanguage TSLanguage;
//TSLanguage *tree_sitter_perl();
import "C"
import "unsafe"

// LanguagePtr returns the raw tree-sitter grammar (`const TSLanguage *`),
// for use with a parsing backend such as common/treesitter NewLanguage().
func LanguagePtr() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_perl())
}
