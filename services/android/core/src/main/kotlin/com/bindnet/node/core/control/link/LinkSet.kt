package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame

/**
 * Os canais até ao computador e qual leva o controle: o mais rápido. Só muda com
 * ganho claro e sem nada premido (a ordem das teclas perdia-se entre dois canais),
 * ou se o atual cair.
 */
internal class LinkSet<P : Path> {
    private val links = mutableListOf<P>()
    private val held = linkedSetOf<Int>()
    private var current: P? = null

    @Synchronized
    fun add(link: P) {
        links += link
        choose()
    }

    @Synchronized
    fun remove(link: P) {
        links -= link
        if (current === link) current = null
        choose()
    }

    @Synchronized
    fun all(): List<P> = links.filter { it.alive }

    /** Canal do controle agora; reavalia a escolha. */
    @Synchronized
    fun choose(): P? {
        val alive = links.filter { it.alive }
        val best = alive.minByOrNull { it.millis ?: UNKNOWN_MS }
        val now = current?.takeIf { it in alive }
        if (best == null || best === now) return best.also { current = it }
        if (now != null && (held.isNotEmpty() || !clearlyFaster(best, now))) return now
        current = best
        // Repõe do outro lado o que está premido: o que se largou sem canal também conta.
        best.send(Frame.held(held))
        return best
    }

    /** Envia pelo canal do controle; false se não há nenhum. */
    @Synchronized
    fun send(frame: Frame): Boolean {
        val link = choose()
        when (frame.kind) {
            Frame.KEY, Frame.BUTTON -> frame.codeAndState().let { (code, down) -> if (down) held += code else held -= code }
            Frame.LEAVE -> held.clear()
        }
        link?.send(frame)
        return link != null
    }

    private fun clearlyFaster(best: Path, now: Path): Boolean {
        val a = best.millis ?: UNKNOWN_MS
        val b = now.millis ?: UNKNOWN_MS
        return b - a >= 1 && a < b * 0.7
    }

    private companion object {
        /** Até à primeira medição, um canal novo não passa à frente de um medido. */
        const val UNKNOWN_MS = 1_000.0
    }
}
