package discover

import "os"

// localVersion e a versao deste Bindnet (BINDNET_VERSION, vinda da etiqueta
// das imagens); vazia em instalacoes sem versao definida.
func localVersion() string { return os.Getenv("BINDNET_VERSION") }

// localMinCompatible e a versao mais antiga com que este build ainda
// interopera (BINDNET_MIN_COMPATIBLE; ver docs/SoT/compatibility.md).
func localMinCompatible() string { return os.Getenv("BINDNET_MIN_COMPATIBLE") }
