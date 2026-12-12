@php
    $labels = [0 => 'Belum tampak', 1 => 'Berkembang', 2 => 'Kuat'];
    $colors = [0 => 'bg-stone-200 text-stone-700', 1 => 'bg-amber-100 text-amber-800', 2 => 'bg-emerald-100 text-emerald-800'];
@endphp
<span class="inline-block rounded px-2 py-0.5 text-xs font-medium {{ $colors[$level] ?? '' }}">{{ $level }} · {{ $labels[$level] ?? '?' }}</span>
