package com.bindnet.node.state

import android.content.Context
import android.os.Build
import com.bindnet.node.core.certificates.Certificates
import com.bindnet.node.core.pairing.DeviceIdentity
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingCrypto
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.pairing.toHex
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.serialization.encodeToString

/**
 * O estado guardado no aparelho. O monitor desta classe é o de todas as alterações
 * ao estado, também as que o repositório faz à volta dele.
 */
internal class NodeStore(context: Context) {
    private val store = SecretStore(context)
    private val state = MutableStateFlow(load())

    val current: StateFlow<NodeState> = state.asStateFlow()

    /** Emparelhamento em vigor, ou null. */
    fun usablePairing(): Pairing? = state.value.pairing?.takeIf { it.usable() }

    @Synchronized
    fun modify(change: (NodeState) -> NodeState) = save(change(state.value))

    @Synchronized
    fun update(id: String, change: (Pairing) -> Pairing) {
        val pairing = state.value.pairing?.takeIf { it.id == id } ?: return
        save(state.value.copy(pairing = change(pairing)))
    }

    @Synchronized
    fun save(value: NodeState) {
        store.write(ProtocolJson.encodeToString(value).toByteArray())
        state.value = value
    }

    private fun load(): NodeState {
        val saved = store.read()?.let { runCatching { ProtocolJson.decodeFromString<NodeState>(String(it)) }.getOrNull() }
        if (saved != null && store.caKey() != null) return saved
        val certificate = Certificates.createCa("Bindnet ${deviceName()}".take(64), store.newCaKeys())
        val fresh = NodeState(Certificates.toPem(certificate))
        store.write(ProtocolJson.encodeToString(fresh).toByteArray())
        return fresh
    }

    fun device(): DeviceIdentity {
        val pem = state.value.caPem
        return DeviceIdentity(PairingCrypto.sha256(Certificates.parse(pem).encoded).toHex(), deviceName(), pem)
    }

    fun deviceName(): String =
        if (Build.MODEL.startsWith(Build.MANUFACTURER, ignoreCase = true)) Build.MODEL else "${Build.MANUFACTURER} ${Build.MODEL}"
}
