@extends('layouts.app')
@section('title', 'Masuk')
@section('content')
<div class="max-w-sm mx-auto bg-white border border-stone-200 rounded-lg p-6">
    <h1 class="text-xl font-semibold mb-1">Masuk</h1>
    <p class="text-sm text-stone-500 mb-4">Sistem evaluasi kemampuan berpikir kritis dalam pemanfaatan Generative AI.</p>
    <form method="POST" action="{{ route('login') }}" class="space-y-3">
        @csrf
        <label class="block text-sm">Email
            <input name="email" type="email" value="{{ old('email') }}" required class="mt-1 w-full rounded border border-stone-300 px-3 py-2">
        </label>
        <label class="block text-sm">Kata sandi
            <input name="password" type="password" required class="mt-1 w-full rounded border border-stone-300 px-3 py-2">
        </label>
        <button class="w-full rounded bg-stone-900 text-white py-2 hover:bg-stone-700">Masuk</button>
    </form>
</div>
@endsection
