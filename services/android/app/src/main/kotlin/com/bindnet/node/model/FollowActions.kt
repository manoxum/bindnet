package com.bindnet.node.model

import com.bindnet.node.core.pairing.VpnGrant
import com.bindnet.node.state.checkChannels
import com.bindnet.node.state.refreshPortal
import com.bindnet.node.state.refreshVpnGrant
import com.bindnet.node.vpn.BindnetVpnService
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.withContext

/** Enquanto o ecrã está visível: espera a decisão ou refresca os serviços. */
suspend fun NodeViewModel.follow() = try {
    connectIfWanted()
    while (true) {
        val pairing = node.current.value.pairing
        withContext(Dispatchers.IO) {
            node.listen(pairing == null)
            refreshDevice()
            if (pairing?.active == true) node.sync()
            else if (pairing != null) runCatching { node.checkDecision() }
                .onSuccess { reason ->
                    node.contactError.value = ""
                    reason?.let(::say)
                    connectIfWanted()
                }
                .onFailure { node.contactError.value = it.message ?: "sem resposta" }
            if (pairing?.active == true) {
                loadVpnGrant()
                loadPortal()
                files.refresh()
                node.checkChannels()
            }
        }
        val deciding = pairing?.active != true || node.vpnGrant.value?.state == VpnGrant.REQUESTED
        delay(if (deciding) 3_000 else 15_000)
    }
} finally {
    node.listen(false)
}

/** Emparelhado quer dizer ligado, a não ser que a pessoa tenha desligado. */
internal fun NodeViewModel.connectIfWanted() {
    val state = node.current.value
    val wanted = state.wanted && state.pairing?.usable() == true && !BindnetVpnService.connection.value.running
    if (wanted) mutable.update { it.copy(connectNow = true) }
}

fun NodeViewModel.connectAsked() = mutable.update { it.copy(connectNow = false) }

internal fun NodeViewModel.loadVpnGrant() {
    val error = runCatching { node.refreshVpnGrant() }.exceptionOrNull()?.message.orEmpty()
    mutable.update { it.copy(vpnError = error) }
}

internal fun NodeViewModel.loadPortal() {
    val error = runCatching { node.refreshPortal() }.exceptionOrNull()?.message.orEmpty()
    mutable.update { it.copy(portalError = error) }
}
