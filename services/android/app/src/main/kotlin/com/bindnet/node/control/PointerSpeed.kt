package com.bindnet.node.control

import android.content.Context
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.setValue

/** Velocidade do touchpad, em percentagem, guardada por computador. */
class PointerSpeed(context: Context) {
    private val store = context.getSharedPreferences("pointer_speed", Context.MODE_PRIVATE)
    private var computer = ""

    var percent by mutableIntStateOf(DEFAULT)
        private set

    val factor: Float get() = percent / 100f

    fun use(name: String) {
        computer = name
        percent = store.getInt(name, DEFAULT)
    }

    fun change(steps: Int) {
        percent = (percent + steps * STEP).coerceIn(MIN, MAX)
        store.edit().putInt(computer, percent).apply()
    }

    private companion object {
        const val DEFAULT = 150
        const val STEP = 25
        const val MIN = 50
        const val MAX = 400
    }
}
