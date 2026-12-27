package com.bindnet.node.files

import com.bindnet.node.state.NodeRepository
import java.io.IOException

/** O emparelhamento em vigor; sem ele a transferência falha. */
internal fun NodeRepository.requirePairing() = usablePairing() ?: throw IOException("sem computador emparelhado")
