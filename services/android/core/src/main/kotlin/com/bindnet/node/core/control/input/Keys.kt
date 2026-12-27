package com.bindnet.node.core.control.input

/** Códigos evdev (linux/input-event-codes.h) das teclas e botões que o app usa. */
object Keys {
    const val LEFT_BUTTON = 0x110
    const val RIGHT_BUTTON = 0x111

    const val ESC = 1
    const val BACKSPACE = 14
    const val TAB = 15
    const val ENTER = 28
    const val CTRL = 29
    const val SHIFT = 42
    const val ALT = 56
    const val HOME = 102
    const val UP = 103
    const val PAGE_UP = 104
    const val LEFT = 105
    const val RIGHT = 106
    const val END = 107
    const val DOWN = 108
    const val PAGE_DOWN = 109
    const val INSERT = 110
    const val DELETE = 111
    const val MUTE = 113
    const val VOLUME_DOWN = 114
    const val VOLUME_UP = 115
    const val SUPER = 125
    const val NEXT = 163
    const val PLAY_PAUSE = 164
    const val PREVIOUS = 165

    /** F1 a F12. */
    fun function(number: Int): Int = if (number <= 10) 58 + number else 76 + number

    private val characters: Map<Char, Int> = buildMap {
        fun row(first: Int, keys: String) = keys.forEachIndexed { index, key -> put(key, first + index) }
        row(2, "1234567890-=")
        row(16, "qwertyuiop[]")
        row(30, "asdfghjkl;'`")
        row(43, "\\zxcvbnm,./")
        put(' ', 57)
    }

    /** Tecla de um carácter num teclado QWERTY, para os atalhos (Ctrl+C); null se não tiver. */
    fun of(character: Char): Int? = characters[character.lowercaseChar()]
}
