package com.bindnet.node.files

import com.bindnet.node.core.files.MeshNode
import com.bindnet.node.core.files.meshNodes
import com.bindnet.node.core.files.nodeFiles
import com.bindnet.node.core.files.setMeshVisible
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.peer.PeerException
import com.bindnet.node.model.setMeshVisible
import com.bindnet.node.state.NodeRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** Os outros nós da malha: com quem trocar, o que partilham e quem pode enviar para aqui. */
internal class MeshExchange(
    private val node: NodeRepository,
    private val scope: CoroutineScope,
    private val mutable: MutableStateFlow<FilesState>,
) {
    private val state: StateFlow<FilesState> get() = mutable

    fun refresh(pairing: Pairing) {
        val mesh = try {
            node.client.meshNodes(pairing)
        } catch (error: Exception) {
            // Recusa ou versão antiga: não há malha. Falha de rede: fica o que se sabia.
            if (error is PeerException) null else return
        }
        mutable.update { state ->
            val kept = state.node?.takeIf { chosen -> mesh?.nodes.orEmpty().any { it.id == chosen.id } }
            state.copy(mesh = mesh, node = kept, nodeFiles = state.nodeFiles.takeIf { kept != null })
        }
        state.value.node?.takeUnless { it.mobile }?.let { loadNode(pairing, it) }
    }

    private fun loadNode(pairing: Pairing, chosen: MeshNode) {
        val result = runCatching { node.client.nodeFiles(pairing, chosen.id) }
        mutable.update { state ->
            if (state.node?.id != chosen.id) state
            else state.copy(nodeFiles = result.getOrNull() ?: state.nodeFiles, nodeError = result.exceptionOrNull()?.let { it.message ?: "sem resposta" }.orEmpty())
        }
    }

    /** Escolhe com quem trocar; null é o computador emparelhado. */
    fun choose(chosen: MeshNode?) {
        if (state.value.node?.id == chosen?.id) return
        mutable.update { it.copy(node = chosen, nodeFiles = null, nodeError = "") }
        val pairing = node.usablePairing() ?: return
        if (chosen != null && !chosen.mobile) scope.launch { loadNode(pairing, chosen) }
    }

    fun setMeshVisible(visible: Boolean, failed: (String) -> Unit) {
        val before = state.value.mesh ?: return
        mutable.update { it.copy(mesh = before.copy(visible = visible)) }
        scope.launch {
            runCatching { node.client.setMeshVisible(node.requirePairing(), visible) }.onFailure { error ->
                mutable.update { it.copy(mesh = it.mesh?.copy(visible = before.visible)) }
                failed(error.message ?: "sem resposta")
            }
        }
    }
}
