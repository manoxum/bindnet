package com.bindnet.node.control

import android.content.pm.ActivityInfo
import android.os.Bundle
import android.view.HapticFeedbackConstants
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.bindnet.node.BindnetApp
import com.bindnet.node.ui.SplashScreen
import com.bindnet.node.ui.control.ControlScreen
import com.bindnet.node.ui.design.BindnetTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Rato, teclado e ecrã do computador. É o único ecrã do app que roda, e só a ver a imagem. */
class ControlActivity : ComponentActivity() {
    private val model: ControlViewModel by viewModels()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        if (savedInstanceState == null) model.startMonitor = intent.getBooleanExtra(EXTRA_MONITOR, false)
        model.onGrab = { window.decorView.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS) }
        var ready by mutableStateOf(false)
        setContent { BindnetTheme { if (ready) ControlScreen(model, ::finish, ::viewing) else SplashScreen() } }
        val size = resources.displayMetrics
        lifecycleScope.launch {
            // Reaberto pelo Android sem passar pelo início: o estado cifrado ainda não foi lido.
            withContext(Dispatchers.IO) { (application as BindnetApp).control }
            ready = true
            repeatOnLifecycle(Lifecycle.State.STARTED) { model.run(size.widthPixels, size.heightPixels) }
        }
    }

    companion object {
        /** Abre já como monitor do computador. */
        const val EXTRA_MONITOR = "monitor"
    }

    private fun viewing(on: Boolean, monitor: Boolean) {
        requestedOrientation = if (on && monitor) ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
        else if (on) ActivityInfo.SCREEN_ORIENTATION_FULL_USER else ActivityInfo.SCREEN_ORIENTATION_USER_PORTRAIT
        WindowCompat.getInsetsController(window, window.decorView).run {
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
            if (on) hide(WindowInsetsCompat.Type.systemBars()) else show(WindowInsetsCompat.Type.systemBars())
        }
    }
}
