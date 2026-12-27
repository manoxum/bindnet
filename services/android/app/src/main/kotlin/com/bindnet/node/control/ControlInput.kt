package com.bindnet.node.control

import android.view.Surface
import com.bindnet.node.core.control.Frame

fun ControlViewModel.point(x: Float, y: Float) {
    send(Frame.pointer(x, y))
}

fun ControlViewModel.key(code: Int) = keys { if (code in modifiers) toggle(code) else tap(code) }

/** Tecla mantida: a repetição é a do computador. */
fun ControlViewModel.hold(code: Int, down: Boolean) {
    send(Frame.key(code, down))
    if (!down) keys { releaseOnce() }
}

fun ControlViewModel.surface(surface: Surface?, released: () -> Unit = {}) = viewer.show(surface, released)

fun ControlViewModel.sound(on: Boolean) = viewer.sound(on)

fun ControlViewModel.monitor(on: Boolean) = viewer.monitor(on)
