package com.bindnet.node.state

import android.content.Context
import com.bindnet.node.core.pairing.ComputerRequest
import com.bindnet.node.core.pairing.PeerIdentity
import com.bindnet.node.core.pairing.PhoneListener
import com.bindnet.node.net.AwakeWifi
import kotlinx.coroutines.flow.MutableStateFlow

/** Deixa, ou não, os computadores da rede encontrarem este celular e pedirem-lhe o emparelhamento. */
internal class NodeVisibility(context: Context, private val store: NodeStore) {
    /** Pedido de um computador à espera da pessoa. */
    val incoming = MutableStateFlow<ComputerRequest?>(null)

    /** Nome com que o computador vê este celular na rede; vazio se não pode ser encontrado. */
    val visibleAs = MutableStateFlow("")
    private var listener: PhoneListener? = null
    private val wifi = AwakeWifi(context)

    /** Mostra ou esconde este celular; a escolha fica guardada. */
    fun setHidden(value: Boolean) = synchronized(store) {
        store.save(store.current.value.copy(hidden = value))
        listen(!value)
    }

    /** Deixa-se encontrar na rede local; só sem computador, com o app aberto e sem estar escondido. */
    fun listen(on: Boolean): Unit = synchronized(store) {
        val state = store.current.value
        val wanted = on && state.pairing == null && !state.hidden
        if (wanted == (listener != null)) return
        listener?.close()
        listener = null
        if (wanted) {
            val me = store.device()
            listener = runCatching { PhoneListener(PeerIdentity(me.fingerprint, me.name)) { incoming.compareAndSet(null, it) } }.getOrNull()
        }
        wifi.set(listener != null)
        visibleAs.value = if (listener != null) store.deviceName() else ""
    }
}
