package discover

import "os"

// localVersion e a versao deste Bindnet (BINDNET_VERSION, vinda da etiqueta
// das imagens); vazia em instalacoes sem versao definida.
func localVersion() string { return os.Getenv("BINDNET_VERSION") }
