package com.bindnet.node.model

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.bindnet.node.BindnetApp
import com.bindnet.node.certificate.CaInstaller
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class NodeViewModel(application: Application) : AndroidViewModel(application) {
    val node = (application as BindnetApp).node
    val files = (application as BindnetApp).files
    val control = (application as BindnetApp).control
    val installer = CaInstaller(application)
    internal val mutable = MutableStateFlow(UiState(caManual = installer.manual))
    val ui: StateFlow<UiState> = mutable.asStateFlow()

    fun refreshDevice() {
        val installed = node.current.value.pairing?.peerCa?.takeIf { it.isNotEmpty() }?.let(installer::installed) ?: true
        val privateDns = node.network.privateDnsForced()
        mutable.update { it.copy(caInstalled = installed, privateDns = privateDns) }
    }

    fun say(text: String) = mutable.update { it.copy(message = text) }

    fun messageShown() = mutable.update { it.copy(message = null) }

    internal fun work(block: suspend CoroutineScope.() -> Unit) {
        if (mutable.value.busy) return
        mutable.update { it.copy(busy = true) }
        viewModelScope.launch(Dispatchers.IO) {
            try {
                block()
            } catch (error: Exception) {
                say(error.message ?: "Não foi possível concluir.")
            } finally {
                mutable.update { it.copy(busy = false) }
            }
        }
    }
}
