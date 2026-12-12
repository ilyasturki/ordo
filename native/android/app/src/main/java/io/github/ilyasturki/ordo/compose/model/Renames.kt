package io.github.ilyasturki.ordo.compose.model

// A cascade in words, the edited category's own rename last: "4 → 5, then 3 → 4" (internal/app describeRenames).
fun describeRenames(renames: List<ClashRename>): String = renames.mapIndexed { i, r ->
    val (from, to) = changing(r.from, r.to)
    val step = "${cut(from)} → ${cut(to)}"
    if (i == renames.lastIndex && i > 0) "then $step" else step
}.joinToString(", ")

private fun cut(text: String) = if (text.length > 14) text.take(13) + "…" else text

// from and to without the text they share around the number that differs.
internal fun changing(from: String, to: String): Pair<String, String> {
    var a = from
    var b = to
    var i = 0
    while (i < a.length && i < b.length && a[i] == b[i]) i++
    while (i > 0 && a[i - 1].isDigit()) i--
    a = a.substring(i)
    b = b.substring(i)
    var j = 0
    while (j < a.length && j < b.length && a[a.length - 1 - j] == b[b.length - 1 - j]) j++
    while (j > 0 && a[a.length - j].isDigit()) j--
    return a.substring(0, a.length - j) to b.substring(0, b.length - j)
}
