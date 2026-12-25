package com.bindnet.node.certificate

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.graphics.Path
import android.graphics.Rect
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.provider.Settings
import android.view.accessibility.AccessibilityEvent
import android.view.accessibility.AccessibilityNodeInfo
import android.widget.Toast
import com.bindnet.node.CaInstaller
import com.bindnet.node.MainActivity
import com.bindnet.node.core.CertificateWalk
import com.bindnet.node.core.PickerLabels
import com.bindnet.node.core.ScreenText
import com.bindnet.node.core.SettingsLabels
import com.bindnet.node.core.WalkStep

/**
 * Faz por si os toques nas definições para instalar a AC (ver CertificateWalk).
 * Só trabalha a pedido do botão do app, só nas definições e no seletor de
 * ficheiros, e desliga a própria permissão no fim.
 */
class CertificateAssistant : AccessibilityService() {
    private val handler = Handler(Looper.getMainLooper())
    private val installer by lazy { CaInstaller(this) }
    private var walk: CertificateWalk? = null
    private var caPem = ""
    private var deadline = 0L

    override fun onServiceConnected() {
        running = this
        val requested = pending
        if (requested == null) disableSelf() else begin(requested)
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit
    override fun onInterrupt() = Unit

    override fun onDestroy() {
        handler.removeCallbacksAndMessages(null)
        running = null
        super.onDestroy()
    }

    private fun begin(ca: String) {
        pending = null
        val labels = settingsLabels(this)
        val screen = runCatching { installer.prepare(ca) }.getOrNull()
        if (labels == null || screen == null) return finish("Não foi possível fazer os passos sozinho. Use «Fazer à mão».")
        caPem = ca
        walk = CertificateWalk(labels, pickerLabels(this), CaInstaller.FILE_NAME)
        deadline = SystemClock.elapsedRealtime() + LIMIT_MS
        startActivity(screen.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK))
        handler.removeCallbacksAndMessages(null)
        handler.postDelayed(::tick, TICK_MS)
    }

    private fun tick() {
        val current = walk ?: return
        val now = SystemClock.elapsedRealtime()
        when {
            current.picked && installer.installed(caPem) -> return finish("Certificado instalado.")
            now > deadline -> return finish("A instalação do certificado não terminou.")
        }
        rootInActiveWindow?.let { root -> follow(current, root, now) }
        handler.postDelayed(::tick, TICK_MS)
    }

    private fun follow(current: CertificateWalk, root: AccessibilityNodeInfo, now: Long) {
        val settings = root.packageName == SETTINGS
        if (!settings && root.packageName !in PICKERS) return
        val nodes = root.all().filter { it.isVisibleToUser && it.label().isNotEmpty() }.toList()
        val texts = nodes.map { ScreenText(it.label(), it.tappable() != null) }
        when (val step = if (settings) current.inSettings(texts, now) else current.inPicker(texts, now)) {
            is WalkStep.Tap -> press(nodes[step.index])
            WalkStep.Scroll -> root.all().lastOrNull { it.isScrollable && it.isVisibleToUser }?.performAction(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD)
            WalkStep.Wait -> Unit
        }
    }

    private fun press(node: AccessibilityNodeInfo) {
        // As linhas de ficheiros aceitam o toque sem se dizerem tocáveis.
        val target = node.tappable() ?: node.lineage().firstOrNull { AccessibilityNodeInfo.AccessibilityAction.ACTION_CLICK in it.actionList }
        if (target?.performAction(AccessibilityNodeInfo.ACTION_CLICK) == true) return
        val area = Rect().also(node::getBoundsInScreen)
        val touch = Path().apply { moveTo(area.exactCenterX(), area.exactCenterY()) }
        dispatchGesture(GestureDescription.Builder().addStroke(GestureDescription.StrokeDescription(touch, 0, 60)).build(), null, null)
    }

    private fun finish(message: String) {
        walk = null
        handler.removeCallbacksAndMessages(null)
        Toast.makeText(this, message, Toast.LENGTH_LONG).show()
        startActivity(Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        disableSelf()
    }

    companion object {
        private const val SETTINGS = "com.android.settings"
        private const val PICKER_CODE = "com.android.documentsui"
        private const val DOWNLOADS = "com.android.providers.downloads"
        private val PICKERS = setOf("com.google.android.documentsui", PICKER_CODE)
        private const val TICK_MS = 350L
        private const val LIMIT_MS = 180_000L
        private var running: CertificateAssistant? = null
        private var pending: String? = null

        /** As definições deste fabricante têm os passos conhecidos. */
        fun supported(context: Context): Boolean = settingsLabels(context) != null

        /** Começa já ou devolve o ecrã onde a pessoa dá a permissão; ao dá-la, começa sozinho. */
        fun start(context: Context, caPem: String): Intent? {
            running?.let {
                it.begin(caPem)
                return null
            }
            pending = caPem
            val row = ComponentName(context, CertificateAssistant::class.java).flattenToString()
            return Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)
                .putExtra(CaInstaller.ROW_KEY, row)
                .putExtra(CaInstaller.ROW_ARGS, Bundle().apply { putString(CaInstaller.ROW_KEY, row) })
        }

        private fun settingsLabels(context: Context): SettingsLabels? = runCatching {
            val resources = context.packageManager.getResourcesForApplication(SETTINGS)
            fun label(name: String) = resources.getString(resources.getIdentifier(name, "string", SETTINGS))
            SettingsLabels(
                label("encryption_and_credential_settings_title"), label("credentials_install"),
                label("ca_certificate"), label("certificate_warning_install_anyway"),
            )
        }.getOrNull()

        /** Textos do seletor; um que falte fica vazio e esse toque não se dá. */
        private fun pickerLabels(context: Context): PickerLabels {
            fun label(app: String, name: String) = runCatching {
                val resources = context.packageManager.getResourcesForApplication(app)
                // O seletor da Google guarda os textos com o nome do pacote original.
                val id = listOf(app, PICKER_CODE).map { resources.getIdentifier(name, "string", it) }.first { it != 0 }
                resources.getString(id)
            }.getOrNull()
            return PickerLabels(PICKERS.firstNotNullOfOrNull { label(it, "drawer_open") }.orEmpty(), label(DOWNLOADS, "root_downloads").orEmpty())
        }
    }
}

private fun AccessibilityNodeInfo.all(): Sequence<AccessibilityNodeInfo> = sequence {
    yield(this@all)
    for (index in 0 until childCount) getChild(index)?.let { yieldAll(it.all()) }
}

/** O texto; nos botões só com ícone, a descrição. */
private fun AccessibilityNodeInfo.label(): String = (text?.ifEmpty { null } ?: contentDescription)?.toString().orEmpty()

private fun AccessibilityNodeInfo.lineage(): Sequence<AccessibilityNodeInfo> = generateSequence(this) { it.parent }.take(7)

/** A linha tocável onde está este texto. */
private fun AccessibilityNodeInfo.tappable(): AccessibilityNodeInfo? = lineage().firstOrNull { it.isClickable }
