@extends('layouts.app')
@section('title', $user->exists ? 'Ubah akun' : 'Akun baru')
@section('content')
<h1 class="text-xl font-semibold mb-4">{{ $user->exists ? 'Ubah akun' : 'Akun baru' }}</h1>
<form method="POST" action="{{ $user->exists ? route('admin.users.update', $user) : route('admin.users.store') }}" class="max-w-md bg-white border border-stone-200 rounded-lg p-5 space-y-3">
    @csrf @if($user->exists) @method('PUT') @endif
    <label class="block text-sm">Nama<input name="name" value="{{ old('name', $user->name) }}" required class="mt-1 w-full rounded border border-stone-300 px-3 py-2"></label>
    <label class="block text-sm">Email<input name="email" type="email" value="{{ old('email', $user->email) }}" required class="mt-1 w-full rounded border border-stone-300 px-3 py-2"></label>
    <label class="block text-sm">Kata sandi {{ $user->exists ? '(kosongkan bila tidak diubah)' : '' }}<input name="password" type="password" {{ $user->exists ? '' : 'required' }} class="mt-1 w-full rounded border border-stone-300 px-3 py-2"></label>
    <label class="block text-sm">Peran
        <select name="role" class="mt-1 w-full rounded border border-stone-300 px-3 py-2">
            @foreach(\App\Models\User::ROLES as $r)<option value="{{ $r }}" @selected(old('role', $user->role) === $r)>{{ $r }}</option>@endforeach
        </select></label>
    <button class="rounded bg-stone-900 text-white px-4 py-2 text-sm">Simpan</button>
</form>
@endsection
