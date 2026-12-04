## Hint 1
`unsafe.SliceData(data)` donne un `*byte` vers le premier élément, `nil` pour une slice nil. Convertis-le pour C en passant par `unsafe.Pointer` : `(*C.uchar)(unsafe.Pointer(unsafe.SliceData(data)))`, et la longueur avec `C.size_t(len(data))`. Passer un pointeur vers une mémoire Go qui ne contient pas de pointeurs (des octets) est autorisé, tant que C ne le garde pas après l'appel.

## Hint 2
Chaque allocation a son propriétaire, et c'est lui qui libère :
```go
cs := C.CString(s)               // malloc : à libérer avec C.free
defer C.free(unsafe.Pointer(cs))
out := C.tl_upper_dup(cs)        // alloué par textlib : à libérer avec C.tl_free
defer C.tl_free(out)
return C.GoString(out)           // copie dans la mémoire Go, avant les defer
```

## Hint 3
```go
h := cgo.NewHandle(f)
defer h.Delete()
// … C.tl_each(p, C.size_t(len(values)), C.uintptr_t(h))
```
Dans `goVisit` : `f := cgo.Handle(h).Value().(func(int32) bool)`. Un handle est un simple entier, que C peut garder et rendre sans gêner le ramasse-miettes.
