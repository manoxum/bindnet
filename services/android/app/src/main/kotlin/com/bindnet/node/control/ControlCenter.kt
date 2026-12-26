package com.bindnet.node.control

import android.content.Context
import com.bindnet.node.NodeRepository
import com.bindnet.node.core.Channel
import com.bindnet.node.core.Pairing
import com.bindnet.node.core.control.ControlAgreement
import com.bindnet.node.core.control.ControlListener
import com.bindnet.node.core.control.ControlSecret
import com.bindnet.node.core.control.ControlSession
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.control.controlAgreement
import com.bindnet.node.core.control.controlKey
import com.bindnet.node.core.control.endControl
import com.bindnet.node.core.control.requestControl
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Acordo de controle como o computador o disse da última vez; null enquanto não respondeu. */
data class ControlState(val agreement: ControlAgreement? = null, val error: String = "", val busy: Boolean = false)

/** Acordo de controle com o computador emparelhado e as ligações que ele permite. */
class ControlCenter(private val context: Context, private val node: NodeRepository) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val mutable = MutableStateFlow(ControlState())
    val state: StateFlow<ControlState> = mutable.asStateFlow()

    /** De que emparelhamento é o acordo guardado. */
    @Volatile private var pairingId = ""

    suspend fun refresh() = withContext(Dispatchers.IO) {
        val pairing = current() ?: return@withContext
        runCatching { node.client.controlAgreement(pairing) }
            .onSuccess { fresh -> if (pairing.id == pairingId) mutable.update { it.copy(agreement = fresh, error = "") } }
            .onFailure { error -> mutable.update { it.copy(error = error.message ?: "sem resposta") } }
    }

    fun request(minutes: Int, screen: Boolean, password: String) = change { node.client.requestControl(it, minutes, screen, password) }

    fun end() = change { pairing -> state.value.agreement?.let { node.client.endControl(pairing, it) } }

    /** Abre os canais do acordo em vigor; null se já não vale. */
    fun open(width: Int, height: Int, listener: ControlListener): ControlSession? {
        val pairing = current() ?: return null
        val agreement = state.value.agreement?.takeIf { it.active() } ?: return null
        val hosts = pairing.channels.filterNot(Channel::isGateway).map(Channel::host).distinct()
        val secret = ControlSecret(pairing.id, controlKey(pairing.sharedKey, agreement.grantId))
        return ControlSession(secret, pairing.issuer, hosts, Greeting(node.deviceName(), "android", width, height), node.network, listener, bluetooth = { bluetoothWire(context, it) })
    }

    fun onNetworkChange(retry: () -> Unit): AutoCloseable = node.network.onChange(retry)

    private fun change(call: (Pairing) -> Unit) {
        if (mutable.value.busy) return
        val pairing = current() ?: return
        mutable.update { it.copy(busy = true, error = "") }
        scope.launch {
            val failure = runCatching { call(pairing) }.exceptionOrNull()
            refresh()
            mutable.update { it.copy(busy = false, error = failure?.let { error -> error.message ?: "Não foi possível concluir." } ?: it.error) }
        }
    }

    @Synchronized
    private fun current(): Pairing? {
        val pairing = node.usablePairing()
        if (pairing?.id.orEmpty() != pairingId) {
            pairingId = pairing?.id.orEmpty()
            mutable.value = ControlState()
        }
        return pairing
    }
}
