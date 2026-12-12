@extends('layouts.app')
@section('title', 'Dasbor Admin')
@section('content')
<h1 class="text-xl font-semibold mb-4">Dasbor Admin</h1>
<div class="grid grid-cols-3 gap-4 mb-6">
    @foreach($counts as $role => $n)
        <div class="bg-white border border-stone-200 rounded-lg p-4"><div class="text-2xl font-semibold">{{ $n }}</div><div class="text-sm text-stone-500">{{ $role }}</div></div>
    @endforeach
</div>
<a class="text-sm underline" href="{{ route('admin.users.index') }}">Kelola akun</a>
@endsection
