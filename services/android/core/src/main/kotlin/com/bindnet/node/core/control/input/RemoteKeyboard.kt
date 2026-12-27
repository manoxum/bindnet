package com.bindnet.node.core.control.input

import com.bindnet.node.core.control.Frame

/** Estado de uma tecla modificadora no ecrã. */
enum class Hold { OFF, ONCE, LOCKED }

/**
 * Traduz o que se escreve no celular em molduras. Texto segue como TEXT, para o
 * computador o escrever em qualquer idioma; com uma modificadora ativa segue como
 * teclas, para os atalhos. As modificadoras ficam mesmo premidas do outro lado: um
 * toque vale para a tecla ou clique seguinte, dois prendem, três largam.
 */
class RemoteKeyboard(private val send: (Frame) -> Unit) {
    private val holds = linkedMapOf(Keys.CTRL to Hold.OFF, Keys.ALT to Hold.OFF, Keys.SHIFT to Hold.OFF, Keys.SUPER to Hold.OFF)
    private var composing = ""

    val modifiers: Map<Int, Hold> get() = holds.toMap()

    fun toggle(modifier: Int) {
        val next = Hold.entries[(holds.getValue(modifier).ordinal + 1) % Hold.entries.size]
        if (next == Hold.ONCE) send(Frame.key(modifier, true))
        if (next == Hold.OFF) send(Frame.key(modifier, false))
        holds[modifier] = next
    }

    fun tap(code: Int) {
        send(Frame.key(code, true))
        send(Frame.key(code, false))
        releaseOnce()
    }

    /** Depois de uma tecla ou de um clique. */
    fun releaseOnce() = holds.filterValues { it == Hold.ONCE }.keys.forEach {
        send(Frame.key(it, false))
        holds[it] = Hold.OFF
    }

    /** Larga tudo sem avisar o outro lado (LEAVE já o faz lá). */
    fun reset() {
        holds.keys.forEach { holds[it] = Hold.OFF }
        composing = ""
    }

    /** O teclado confirmou texto; substitui o que estava a compor. */
    fun commit(text: String) {
        compose(text)
        composing = ""
    }

    /** O texto em composição já se vê no computador: só segue o que mudou. */
    fun compose(text: String) {
        val kept = composing.commonPrefixWith(text)
        erase(composing.substring(kept.length))
        type(text.substring(kept.length))
        composing = text
    }

    fun finishComposing() {
        composing = ""
    }

    private fun erase(text: String) = repeat(text.codePointCount(0, text.length)) { tap(Keys.BACKSPACE) }

    private fun type(text: String) {
        val plain = StringBuilder()
        fun flush() {
            if (plain.isNotEmpty()) send(Frame.text(plain.toString()))
            plain.clear()
        }
        for (character in text) {
            val code = when (character) {
                '\n' -> Keys.ENTER
                '\t' -> Keys.TAB
                else -> if (holding()) Keys.of(character) else null
            }
            if (code == null) plain.append(character)
            else {
                flush()
                tap(code)
            }
        }
        flush()
        if (text.isNotEmpty()) releaseOnce()
    }

    private fun holding() = holds.values.any { it != Hold.OFF }
}
