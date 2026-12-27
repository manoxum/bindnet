package com.bindnet.node.ui.control

import android.os.SystemClock
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput
import com.bindnet.node.core.control.input.Finger
import com.bindnet.node.core.control.input.TouchReader

/** Entrega os dedos (em dp) a um leitor de gestos e acorda-o quando ele pede. */
fun Modifier.touches(reader: TouchReader): Modifier = pointerInput(reader) {
    awaitPointerEventScope {
        while (true) {
            val wait = reader.nextTick?.let { it - SystemClock.uptimeMillis() }
            val event = if (wait == null) awaitPointerEvent() else withTimeoutOrNull(maxOf(1, wait)) { awaitPointerEvent() }
            if (event == null) {
                reader.tick(SystemClock.uptimeMillis())
                continue
            }
            val fingers = event.changes.filter { it.pressed }.map { Finger(it.id.value, it.position.x.toDp().value, it.position.y.toDp().value) }
            reader.update(fingers, event.changes.maxOf { it.uptimeMillis })
            event.changes.forEach { it.consume() }
        }
    }
}

/** Ao sair, levanta os dedos: nada fica premido no computador. */
@Composable
fun ReleaseOnLeave(reader: TouchReader) = DisposableEffect(reader) {
    onDispose {
        reader.update(emptyList(), SystemClock.uptimeMillis())
        reader.nextTick?.let(reader::tick)
    }
}
