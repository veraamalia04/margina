@extends('layouts.app')
@section('title', 'Perbandingan')
@section('content')
@php $f = fn ($v, $d = 3) => $v === null ? '-' : number_format($v, $d, ',', '.'); @endphp
<div class="flex items-center mb-4"><h1 class="text-xl font-semibold">Perbandingan: {{ $assignment->title }}</h1>
    <form class="ml-auto text-sm flex gap-2 items-center" method="GET">
        <select name="method" class="rounded border border-stone-300 px-2 py-1" onchange="this.form.submit()">
            @foreach(['baseline', 'embedding'] as $m)<option value="{{ $m }}" @selected($method === $m)>{{ $m }}</option>@endforeach
        </select></form></div>

@if($pendingCount > 0)<div class="mb-4 rounded border border-amber-300 bg-amber-50 px-4 py-2 text-sm">{{ $pendingCount }} penilaian masih berbeda antarpenilai dan belum menjadi data acuan. Selesaikan di halaman respons.</div>@endif

@if($overall['n'] === 0)
    <p class="text-sm text-stone-500">Belum ada pasangan data acuan dan hasil sistem untuk metode ini. Pastikan respons sudah dinilai (kesepakatan atau keputusan akhir) dan dianalisis.</p>
@else
<div class="grid grid-cols-2 md:grid-cols-5 gap-3 mb-6">
    @foreach([['Weighted kappa sistem vs acuan', $f($overall['kappa'])], ['Kesepakatan persis', $f($overall['exact'] === null ? null : $overall['exact'] * 100, 1).' %'], ['Selisih ≤ 1 tingkat', $f($overall['adjacent'] === null ? null : $overall['adjacent'] * 100, 1).' %'], ['Macro F1', $f($overall['report']['macro_f1'])], ['Pasangan data', $overall['n']]] as [$l, $v])
        <div class="bg-white border border-stone-200 rounded-lg p-3"><div class="text-xl font-semibold">{{ $v }}</div><div class="text-xs text-stone-500">{{ $l }}</div></div>
    @endforeach
</div>
<p class="text-xs text-stone-500 mb-6">Pembanding: kesepakatan antarpenilai manusia, weighted kappa {{ $f($inter['kappa']) }} dan kesepakatan persis {{ $f($inter['exact'] === null ? null : $inter['exact'] * 100, 1) }} % pada {{ $inter['n'] }} pasangan (sebelum penyelesaian perbedaan). Patokan awal kappa ≥ 0,61; ambang final ditetapkan bersama pembimbing.</p>

<div class="grid md:grid-cols-2 gap-6 mb-6">
    <div><h2 class="font-semibold mb-2 text-sm">Confusion matrix (semua indikator)</h2>@include('partials.confusion', ['matrix' => $overall['confusion']])</div>
    <div><h2 class="font-semibold mb-2 text-sm">Precision, recall, F1 per tingkat</h2>
        <table class="text-sm border border-stone-200 bg-white"><thead><tr class="text-left text-stone-500"><th class="p-1.5">Tingkat</th><th class="p-1.5">Precision</th><th class="p-1.5">Recall</th><th class="p-1.5">F1</th><th class="p-1.5">Jumlah acuan</th></tr></thead><tbody>
        @foreach($overall['report']['classes'] as $c => $r)<tr><td class="p-1.5">{{ $c }}</td><td class="p-1.5">{{ $f($r['precision']) }}</td><td class="p-1.5">{{ $f($r['recall']) }}</td><td class="p-1.5">{{ $f($r['f1']) }}</td><td class="p-1.5">{{ $r['support'] }}</td></tr>@endforeach</tbody></table></div>
</div>

<h2 class="font-semibold mb-2 text-sm">Per indikator</h2>
<table class="w-full bg-white border border-stone-200 text-sm mb-6"><thead class="text-left text-stone-500 border-b border-stone-200"><tr><th class="p-2">Indikator</th><th class="p-2">n</th><th class="p-2">Weighted kappa</th><th class="p-2">Kesepakatan persis</th></tr></thead><tbody>
@foreach($perIndicator as $p)<tr class="border-b border-stone-100"><td class="p-2">{{ $p['name'] }}</td><td class="p-2">{{ $p['n'] }}</td><td class="p-2">{{ $f($p['kappa']) }}</td><td class="p-2">{{ $f($p['exact'] === null ? null : $p['exact'] * 100, 1) }} %</td></tr>@endforeach</tbody></table>

<h2 class="font-semibold mb-2 text-sm">Analisis kesalahan ({{ $diff->count() }} kasus berbeda)</h2>
<p class="text-xs text-stone-500 mb-2">Rata-rata panjang respons: kasus berbeda {{ $lengths['diff'] ?? '-' }} karakter, kasus sesuai {{ $lengths['same'] ?? '-' }} karakter. Selisih besar menandakan sistem mungkin bergantung pada panjang tulisan.</p>
<table class="w-full bg-white border border-stone-200 text-sm"><thead class="text-left text-stone-500 border-b border-stone-200"><tr><th class="p-2">Kode</th><th class="p-2">Indikator</th><th class="p-2">Acuan</th><th class="p-2">Sistem</th><th class="p-2">Bukti sistem</th></tr></thead><tbody>
@foreach($diff as $d)<tr class="border-b border-stone-100 align-top"><td class="p-2 font-mono"><a class="underline" href="{{ route('dosen.responses.show', $d['response_id']) }}">{{ $d['participant_code'] }}</a></td><td class="p-2">{{ $d['indicator'] }}</td><td class="p-2">{{ $d['ref'] }}</td><td class="p-2">{{ $d['sys'] }}</td><td class="p-2 italic text-stone-600">{{ $d['evidence'] }}</td></tr>@endforeach</tbody></table>
@endif
@endsection
