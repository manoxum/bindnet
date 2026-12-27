package com.bindnet.node.certificate

import android.view.accessibility.AccessibilityNodeInfo

internal fun AccessibilityNodeInfo.all(): Sequence<AccessibilityNodeInfo> = sequence {
    yield(this@all)
    for (index in 0 until childCount) getChild(index)?.let { yieldAll(it.all()) }
}

/** O texto; nos botões só com ícone, a descrição. */
internal fun AccessibilityNodeInfo.label(): String = (text?.ifEmpty { null } ?: contentDescription)?.toString().orEmpty()

internal fun AccessibilityNodeInfo.lineage(): Sequence<AccessibilityNodeInfo> = generateSequence(this) { it.parent }.take(7)

/** A linha tocável onde está este texto. */
internal fun AccessibilityNodeInfo.tappable(): AccessibilityNodeInfo? = lineage().firstOrNull { it.isClickable }
