package com.bindnet.node.core.control

import java.nio.ByteBuffer
import kotlinx.serialization.Serializable

/** Uma moldura já decifrada: tipo e dados (tabela em docs/SoT/remote-control.md). Inteiros em big-endian. */
class Frame(val kind: Int, val data: ByteArray = ByteArray(0)) {
    companion object {
        const val HELLO = 1
        const val PING = 2
        const val PONG = 3
        const val LEAVE = 11
        const val MOTION = 12
        const val BUTTON = 13
        const val SCROLL = 14
        const val KEY = 15
        const val HELD = 16
        const val TEXT = 17
        const val CLIPBOARD = 20
        const val CLIPBOARD_REQUEST = 21
        const val OFFER = 30
        const val ANSWER = 31
        const val VIEW = 40
        const val VIEW_STOP = 41
        const val VIEW_INFO = 42
        const val VIDEO = 43
        const val AUDIO = 44
        const val POINTER = 45
        /** O computador pede que este aparelho seja um monitor extra dele. */
        const val SHOW_MONITOR = 46

        /** Maior conteúdo cifrado aceite numa moldura. */
        const val MAX_SIZE = 4 shl 20
        const val MAX_CLIPBOARD = 1 shl 20

        fun motion(dx: Float, dy: Float) = Frame(MOTION, ByteBuffer.allocate(8).putFloat(dx).putFloat(dy).array())

        /** 120 = um passo; positivo desce ou vai para a direita. */
        fun scroll(dx: Int, dy: Int) = Frame(SCROLL, ByteBuffer.allocate(8).putInt(dx).putInt(dy).array())

        fun key(code: Int, down: Boolean) = Frame(KEY, code(code, down))

        fun button(code: Int, down: Boolean) = Frame(BUTTON, code(code, down))

        fun held(codes: Collection<Int>) =
            Frame(HELD, ByteBuffer.allocate(2 * codes.size).also { data -> codes.forEach { data.putShort(it.toShort()) } }.array())

        fun text(value: String) = Frame(TEXT, value.toByteArray())

        /** x e y de 0 a 1 no ecrã visto. */
        fun pointer(x: Float, y: Float) =
            Frame(POINTER, ByteBuffer.allocate(4).putShort(share(x)).putShort(share(y)).array())

        private fun share(value: Float) = (value.coerceIn(0f, 1f) * 65535).toInt().toShort()

        private fun code(code: Int, down: Boolean) =
            ByteBuffer.allocate(3).putShort(code.toShort()).put(if (down) 1 else 0).array()
    }

    /** Junta um movimento ao anterior ainda por enviar. */
    internal fun plus(next: Frame): Frame {
        val a = ByteBuffer.wrap(data)
        val b = ByteBuffer.wrap(next.data)
        return motion(a.getFloat(0) + b.getFloat(0), a.getFloat(4) + b.getFloat(4))
    }

    internal fun codeAndState(): Pair<Int, Boolean> = ByteBuffer.wrap(data).let { (it.getShort(0).toInt() and 0xffff) to (it.get(2) != 0.toByte()) }
}

/** Conteúdo de HELLO. */
@Serializable
data class Greeting(
    val name: String = "",
    val os: String = "",
    val width: Int = 0,
    val height: Int = 0,
    val accepts: Boolean = false,
    val addresses: List<String>? = emptyList(),
    /** Endereço Bluetooth do computador; vazio com ele desligado. */
    val bluetooth: String = "",
)

@Serializable
data class ViewRequest(
    val width: Int,
    val fps: Int,
    val audio: Boolean,
    val height: Int = 0,
    /** Monitor virtual novo no computador, do tamanho deste aparelho. */
    val extend: Boolean = false,
)

@Serializable
data class ViewInfo(val width: Int = 0, val height: Int = 0, val error: String = "")

/** OFFER (só o que aqui interessa) e ANSWER. */
@Serializable
internal data class FileAnswer(val id: Long, val error: String = "")

/** Uma imagem H.264 (Annex B) ou um pacote Opus, com o instante em que foi captado. */
class MediaPacket(val micros: Long, val data: ByteArray, val offset: Int, val key: Boolean = false) {
    val size: Int get() = data.size - offset

    companion object {
        fun video(data: ByteArray): MediaPacket? =
            if (data.size <= 9) null else MediaPacket(ByteBuffer.wrap(data).getLong(1), data, 9, data[0].toInt() and 1 != 0)

        fun audio(data: ByteArray): MediaPacket? =
            if (data.size <= 8) null else MediaPacket(ByteBuffer.wrap(data).getLong(0), data, 8)
    }
}
