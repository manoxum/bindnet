package com.bindnet.node.control.media

import android.view.Surface
import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.MediaPacket
import com.bindnet.node.core.control.ViewInfo
import com.bindnet.node.core.control.ViewRequest
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.pairing.request
import com.bindnet.node.files.describe
import kotlinx.serialization.encodeToString

/** Imagem do computador; width 0 enquanto não chegou nenhuma. */
data class ViewState(val width: Int = 0, val height: Int = 0, val error: String = "", val sound: Boolean = true, val monitor: Boolean = false)

/** Pede a imagem e o som do computador e entrega-os aos descodificadores. */
class RemoteViewer(private val send: (Frame) -> Unit, private val change: ((ViewState) -> ViewState) -> Unit) : AutoCloseable {
    var maxWidth = 0
    var minWidth = 0
    private var monitor = false
    private var picture: RemotePicture? = null
    private var speaker: RemoteSound? = null
    private var sound = true
    private var watching = false

    /** Há onde mostrar a imagem, ou deixou de haver (null). */
    @Synchronized
    fun show(surface: Surface?, released: () -> Unit) {
        if (surface == null && picture == null) return released()
        val player = picture ?: RemotePicture(::request, ::fail).also { picture = it }
        player.show(surface, released)
        watching = surface != null
        if (watching) request()
    }

    @Synchronized
    fun sound(on: Boolean) {
        sound = on
        if (!on) silence()
        change { it.copy(sound = on) }
        request()
    }

    /** Ver o ecrã principal ou ser um monitor a mais do computador. */
    @Synchronized
    fun monitor(on: Boolean) {
        monitor = on
        if (on) silence()
        change { it.copy(monitor = on, width = 0, height = 0, error = "") }
        request()
    }

    /** Voltou a haver canal. */
    fun resume() = request()

    @Synchronized
    private fun request() {
        if (!watching) return
        val width = maxWidth.coerceIn(MIN_WIDTH, MAX_WIDTH)
        // Deitado, com as proporções deste aparelho.
        val height = if (maxWidth > 0) width * minWidth / maxWidth else 0
        val wanted = ViewRequest(width, FPS, sound && !monitor, height, monitor)
        send(Frame(Frame.VIEW, ProtocolJson.encodeToString(wanted).toByteArray()))
    }

    /** O computador deixa de enviar; a Surface continua cá. */
    @Synchronized
    fun pause() {
        if (watching) send(Frame(Frame.VIEW_STOP))
        silence()
    }

    /** Saiu-se do ecrã do computador. */
    @Synchronized
    fun stop() {
        pause()
        watching = false
        picture?.close()
        picture = null
        monitor = false
        change { ViewState(sound = sound) }
    }

    fun receive(frame: Frame) {
        when (frame.kind) {
            Frame.VIEW_INFO -> runCatching { ProtocolJson.decodeFromString<ViewInfo>(String(frame.data)) }.onSuccess(::describe)
            Frame.VIDEO -> MediaPacket.video(frame.data)?.let { player()?.play(it) }
            Frame.AUDIO -> MediaPacket.audio(frame.data)?.let { speaker()?.play(it) }
        }
    }

    private fun describe(info: ViewInfo) {
        if (info.error.isNotEmpty()) return fail(info.error)
        player()?.resize(info.width, info.height)
        change { it.copy(width = info.width, height = info.height, error = "") }
    }

    private fun fail(reason: String) = change { it.copy(error = reason) }

    @Synchronized
    private fun player(): RemotePicture? = picture?.takeIf { watching }

    @Synchronized
    private fun speaker(): RemoteSound? = if (watching && sound) speaker ?: RemoteSound().also { speaker = it } else null

    private fun silence() {
        speaker?.close()
        speaker = null
    }

    override fun close() = stop()

    private companion object {
        const val FPS = 30
        const val MIN_WIDTH = 640
        const val MAX_WIDTH = 1920
    }
}
