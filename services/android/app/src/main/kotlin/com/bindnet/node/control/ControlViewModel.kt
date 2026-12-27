package com.bindnet.node.control

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import com.bindnet.node.BindnetApp
import com.bindnet.node.control.media.RemoteViewer
import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.connectionGrant
import com.bindnet.node.core.control.input.Keys
import com.bindnet.node.core.control.input.PadOutput
import com.bindnet.node.core.control.input.RemoteKeyboard
import com.bindnet.node.core.control.link.ControlSession
import com.bindnet.node.model.follow
import com.bindnet.node.net.AwakeWifi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update

/**
 * Sessão de controle enquanto o ecrã está visível. Usado só na thread principal; o que
 * chega do computador vem das threads dos canais e só mexe em fluxos e nos leitores.
 */
class ControlViewModel(application: Application) : AndroidViewModel(application), PadOutput {
    private val center by lazy { (application as BindnetApp).control }
    internal val mutable = MutableStateFlow(RemoteState())
    val state: StateFlow<RemoteState> = mutable.asStateFlow()
    private val keyboard = RemoteKeyboard { send(it) }
    val clipboard = RemoteClipboard(application) { send(it) }
    val pointerSpeed = PointerSpeed(application)
    internal val viewer = RemoteViewer({ send(it) }) { change -> mutable.update { it.copy(view = change(it.view)) } }
    /** Em poupança de energia o Wi-Fi junta os pacotes e o rato anda aos saltos. */
    private val wifi = AwakeWifi(application)
    private var session: ControlSession? = null
    private var arrivals: Arrivals? = null
    private var grant = ""

    /** Pedido pela atividade: vibrar ao começar a arrastar. */
    var onGrab: () -> Unit = {}

    /** Corre enquanto o ecrã está visível; ao ser cancelado larga tudo e fecha os canais. */
    suspend fun run(width: Int, height: Int) {
        val network = center.onNetworkChange { session?.retryNow() }
        viewer.maxWidth = maxOf(width, height)
        viewer.minWidth = minOf(width, height)
        wifi.set(true)
        try {
            while (true) {
                follow(width, height)
                center.refresh()
                follow(width, height)
                delay(REFRESH_MS)
            }
        } finally {
            network.close()
            wifi.set(false)
            close()
        }
    }

    /** Aberto para ser monitor: pede a imagem logo que haja acordo. */
    var startMonitor = false

    /** Abre, mantém ou fecha a sessão conforme os acordos que o computador disse. */
    private fun follow(width: Int, height: Int) {
        val known = center.state.value
        if (known.agreement == null && known.display == null) return
        val agreement = connectionGrant(known.agreement, known.display)
        val valid = agreement != null
        // Só o acordo de controle dá o rato e o teclado; o de ecrã externo só mostra.
        val controls = known.agreement?.controls() == true
        val screen = controls && known.agreement?.screen == true
        // O monitor extra é autorizado no computador, sem precisar de «ver o ecrã» no acordo.
        mutable.update { it.copy(over = !valid, controls = controls, screen = screen, viewing = it.viewing && valid && (screen || it.view.monitor)) }
        if (valid && startMonitor) {
            startMonitor = false
            showMonitor()
        }
        if (agreement != null && session != null && grant == agreement.grantId) return
        close()
        if (agreement == null) return
        grant = agreement.grantId
        val listener = Arrivals(this).also { arrivals = it }
        session = center.open(width, height, listener)
    }

    private fun close() {
        viewer.pause()
        arrivals?.live = false
        session?.close()
        session = null
        keyboard.reset()
        mutable.update { it.copy(links = emptyList(), modifiers = keyboard.modifiers) }
    }

    internal fun send(frame: Frame): Boolean = session?.send(frame) == true

    override fun move(dx: Float, dy: Float) {
        send(Frame.motion(dx * pointerSpeed.factor, dy * pointerSpeed.factor))
    }

    override fun scroll(dx: Int, dy: Int) {
        send(Frame.scroll(dx, dy))
    }

    override fun button(code: Int, down: Boolean) {
        send(Frame.button(code, down))
        if (!down) keys { releaseOnce() }
    }

    override fun grabbed() = onGrab()

    fun keys(change: RemoteKeyboard.() -> Unit) {
        keyboard.change()
        mutable.update { it.copy(modifiers = keyboard.modifiers) }
    }

    fun watch(on: Boolean) {
        mutable.update { it.copy(viewing = on && it.screen) }
        if (!on) viewer.stop()
    }

    internal fun showMonitor() {
        monitor(true)
        mutable.update { it.copy(viewing = true) }
    }

    override fun onCleared() {
        close()
        viewer.close()
    }

    companion object {
        private const val REFRESH_MS = 10_000L
        val MODIFIERS = listOf(Keys.CTRL to "Ctrl", Keys.ALT to "Alt", Keys.SHIFT to "Shift", Keys.SUPER to "Super")
    }
}
