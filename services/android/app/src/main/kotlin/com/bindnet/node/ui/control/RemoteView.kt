package com.bindnet.node.ui.control

import android.graphics.SurfaceTexture
import android.view.Surface
import android.view.TextureView
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import com.bindnet.node.control.ControlViewModel
import com.bindnet.node.control.RemoteState
import com.bindnet.node.control.monitor
import com.bindnet.node.control.point
import com.bindnet.node.control.sound
import com.bindnet.node.control.surface
import com.bindnet.node.core.control.input.DirectOutput
import com.bindnet.node.core.control.input.DirectTouch
import com.bindnet.node.core.control.input.Touchpad
import com.bindnet.node.core.control.picture.PictureFrame
import com.bindnet.node.ui.design.Icons

/** O ecrã do computador, com toque direto na imagem ou usado como touchpad. */
@Composable
fun RemoteView(model: ControlViewModel, state: RemoteState, keyboard: SoftKeyboard) {
    var direct by rememberSaveable { mutableStateOf(true) }
    var keys by rememberSaveable { mutableStateOf(false) }
    val close = { keyboard.close(); model.watch(false) }
    BackHandler(onBack = close)
    Column(Modifier.fillMaxSize().background(Color.Black).safeDrawingPadding().imePadding()) {
        Row(Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainerLow), verticalAlignment = Alignment.CenterVertically) {
            Tool(Icons.Back, "Sair do ecrã", onClick = close)
            LinkPill(state.link)
            Spacer(Modifier.weight(1f))
            val monitor = state.view.monitor
            if (state.screen) Tool(Icons.Monitor, if (monitor) "Voltar a ver o ecrã principal" else "Usar como monitor extra", monitor) {
                keys = false
                keyboard.close()
                model.monitor(!monitor)
            }
            // Como monitor extra só se vê: o rato e o teclado são os do computador.
            if (!monitor) Tool(if (direct) Icons.Pointer else Icons.Mouse, if (direct) "Usar como touchpad" else "Tocar na imagem") { direct = !direct }
            if (!monitor) Tool(if (state.view.sound) Icons.VolumeUp else Icons.Mute, if (state.view.sound) "Desligar o som" else "Ouvir o som") { model.sound(!state.view.sound) }
            if (!monitor) Tool(Icons.Keyboard, "Teclado", keys) {
                keys = !keys
                if (keys) keyboard.open() else keyboard.close()
            }
        }
        BoxWithConstraints(Modifier.fillMaxWidth().weight(1f).clipToBounds()) {
            Picture(model, state, direct, maxWidth.value, maxHeight.value)
            val note = state.view.error.ifEmpty { if (state.link == null) "À procura do computador…" else if (state.view.width == 0) "À espera da imagem…" else "" }
            if (note.isNotEmpty()) Text(note, Modifier.align(Alignment.Center).padding(24.dp), Color.White, textAlign = TextAlign.Center)
        }
        if (keys) Box(Modifier.background(MaterialTheme.colorScheme.background).padding(6.dp)) { KeyRow(model, state.modifiers) }
    }
}

@Composable
private fun Tool(icon: ImageVector, label: String, on: Boolean = false, onClick: () -> Unit) =
    IconButton(onClick) { Icon(icon, label, Modifier.size(22.dp), if (on) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface) }

@Composable
private fun Picture(model: ControlViewModel, state: RemoteState, direct: Boolean, areaWidth: Float, areaHeight: Float) {
    var frame by remember { mutableStateOf(PictureFrame(areaWidth, areaHeight, 0f, 0f)) }
    val placed = frame.copy(areaWidth = areaWidth, areaHeight = areaHeight, width = state.view.width.toFloat(), height = state.view.height.toFloat()).clamped()
    SideEffect { frame = placed }
    val touch = remember(model) {
        DirectTouch(object : DirectOutput {
            override fun point(x: Float, y: Float) = frame.share(x, y).let { (across, down) -> model.point(across, down) }
            override fun button(code: Int, down: Boolean) = model.button(code, down)
            override fun zoom(x: Float, y: Float, scale: Float, dx: Float, dy: Float) { frame = frame.zoomed(x, y, scale, dx, dy) }
            override fun grabbed() = model.grabbed()
        })
    }
    val pad = remember(model) { Touchpad(model) }
    val reader = if (direct) touch else pad
    ReleaseOnLeave(reader)
    Box(Modifier.fillMaxSize()) {
        // A TextureView ocupa a área toda e a camada põe-na no sítio da imagem.
        AndroidView(
            { context -> TextureView(context).apply { surfaceTextureListener = SurfaceFeed(model) } },
            Modifier.fillMaxSize().graphicsLayer {
                transformOrigin = TransformOrigin(0f, 0f)
                scaleX = if (areaWidth > 0) placed.shownWidth / areaWidth else 0f
                scaleY = if (areaHeight > 0) placed.shownHeight / areaHeight else 0f
                translationX = placed.left.dp.toPx()
                translationY = placed.top.dp.toPx()
            },
        )
        if (!state.view.monitor) Box(Modifier.fillMaxSize().touches(reader))
    }
}

/** Entrega a Surface ao descodificador e só a larga quando ele já não a usa. */
private class SurfaceFeed(private val model: ControlViewModel) : TextureView.SurfaceTextureListener {
    private var surface: Surface? = null

    override fun onSurfaceTextureAvailable(texture: SurfaceTexture, width: Int, height: Int) {
        surface = Surface(texture).also { model.surface(it) }
    }

    override fun onSurfaceTextureDestroyed(texture: SurfaceTexture): Boolean {
        val old = surface
        surface = null
        model.surface(null) {
            old?.release()
            texture.release()
        }
        return false
    }

    override fun onSurfaceTextureSizeChanged(texture: SurfaceTexture, width: Int, height: Int) = Unit
    override fun onSurfaceTextureUpdated(texture: SurfaceTexture) = Unit
}
