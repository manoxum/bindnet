package com.bindnet.node.control

import android.content.Context
import com.bindnet.node.core.Channel
import com.bindnet.node.core.control.ControlAgreement
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.control.Session
import com.bindnet.node.core.control.connectionGrant
import com.bindnet.node.core.control.controlAgreement
import com.bindnet.node.core.control.controlKey
import com.bindnet.node.core.control.endControl
import com.bindnet.node.core.control.link.ControlListener
import com.bindnet.node.core.control.link.ControlSecret
import com.bindnet.node.core.control.link.ControlSession
import com.bindnet.node.core.control.requestControl
import com.bindnet.node.core.control.requestDisplay
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.state.NodeRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Os acordos como o computador os disse da última vez; null enquanto não respondeu. */
data class ControlState(
    val agreement: ControlAgreement? = null,
    val display: ControlAgreement? = null,
    val error: String = "",
    /** Porque não se sabe do ecrã externo (um computador antigo não o tem). */
    val displayError: String = "",
    val busy: Boolean = false,
) {
    fun of(session: Session): ControlAgreement? = if (session == Session.CONTROL) agreement else display

    fun problem(session: Session): String = if (session == Session.CONTROL) error else displayError.ifEmpty { error }

    val pending: Boolean get() = agreement?.pending == true || display?.pending == true
}

/** Acordos de controle e de ecrã externo com o computador, e as ligações que permitem. */
class ControlCenter(private val context: Context, private val node: NodeRepository) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val mutable = MutableStateFlow(ControlState())
    val state: StateFlow<ControlState> = mutable.asStateFlow()

    /** De que emparelhamento são os acordos guardados. */
    @Volatile private var pairingId = ""

    suspend fun refresh() = withContext(Dispatchers.IO) {
        val pairing = current() ?: return@withContext
        runCatching { node.client.controlAgreement(pairing) }
            .onSuccess { fresh -> if (pairing.id == pairingId) mutable.update { it.copy(agreement = fresh, error = "") } }
            .onFailure { error -> mutable.update { it.copy(error = error.message ?: "sem resposta") } }
        runCatching { node.client.controlAgreement(pairing, Session.DISPLAY) }
            .onSuccess { fresh -> if (pairing.id == pairingId) mutable.update { it.copy(display = fresh, displayError = "") } }
            .onFailure { error -> mutable.update { it.copy(displayError = error.message ?: "sem resposta") } }
    }

    /** Senha de acesso guardada para este computador; vazia se não há. */
    val savedPassword: String get() = node.usablePairing()?.accessPassword.orEmpty()

    /** Com [remember], a senha fica guardada se o pedido chegar a ser feito (uma errada não chega). */
    fun request(minutes: Int, screen: Boolean, password: String, remember: Boolean) = change(Session.CONTROL) {
        node.client.requestControl(it, minutes, screen, password)
        if (remember && password.isNotEmpty()) node.rememberPassword(it.id, password)
    }

    fun forgetPassword() {
        current()?.let { node.rememberPassword(it.id, "") }
    }

    fun requestDisplay(minutes: Int) = change(Session.DISPLAY) { node.client.requestDisplay(it, minutes) }

    fun end(session: Session) = change(session) { pairing -> state.value.of(session)?.let { node.client.endControl(pairing, it, session) } }

    /** Abre os canais do acordo em vigor; null se já nenhum vale. */
    fun open(width: Int, height: Int, listener: ControlListener): ControlSession? {
        val pairing = current() ?: return null
        val agreement = connectionGrant(state.value.agreement, state.value.display) ?: return null
        val hosts = pairing.channels.filterNot(Channel::isGateway).map(Channel::host).distinct()
        val secret = ControlSecret(pairing.id, controlKey(pairing.sharedKey, agreement.grantId))
        return ControlSession(secret, pairing.issuer, hosts, Greeting(node.deviceName(), "android", width, height), node.network, listener, bluetooth = { bluetoothWire(context, it) })
    }

    fun onNetworkChange(retry: () -> Unit): AutoCloseable = node.network.onChange(retry)

    private fun change(session: Session, call: (Pairing) -> Unit) {
        if (mutable.value.busy) return
        val pairing = current() ?: return
        mutable.update { it.copy(busy = true, error = "", displayError = "") }
        scope.launch {
            val failure = runCatching { call(pairing) }.exceptionOrNull()
            refresh()
            val message = failure?.let { it.message ?: "Não foi possível concluir." }
            mutable.update {
                when {
                    message == null -> it.copy(busy = false)
                    session == Session.CONTROL -> it.copy(busy = false, error = message)
                    else -> it.copy(busy = false, displayError = message)
                }
            }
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
