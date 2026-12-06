import { Form, Head, usePage } from '@inertiajs/react';
import ThemeToggle from '@/components/ThemeToggle';

export default function Login() {
    const { name, status } = usePage().props;

    return (
        <div className="flex min-h-screen items-center justify-center p-6">
            <Head title="Log in" />
            <div className="absolute top-4 right-4">
                <ThemeToggle />
            </div>
            <div className="panel w-full max-w-sm p-8">
                <div className="mb-6 flex items-center gap-2 font-bold">
                    <span className="flex size-7 items-center justify-center rounded-md bg-indigo-600 text-sm text-white">
                        D
                    </span>
                    {name}
                </div>
                <h1 className="text-xl font-bold">Log in</h1>
                <p className="mb-6 text-sm text-zinc-500">There's no sign-up. Ask an admin for an account.</p>
                {status && <p className="mb-4 text-sm text-emerald-600">{status}</p>}

                <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="flex flex-col gap-1 text-sm font-medium">
                                Email
                                <input
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    autoFocus
                                    required
                                    className="input"
                                />
                                {errors.email && <span className="font-normal text-red-600">{errors.email}</span>}
                            </label>
                            <label className="flex flex-col gap-1 text-sm font-medium">
                                Password
                                <input
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    className="input"
                                />
                                {errors.password && <span className="font-normal text-red-600">{errors.password}</span>}
                            </label>
                            <label className="flex items-center gap-2 text-sm">
                                <input name="remember" type="checkbox" value="1" className="accent-indigo-600" />
                                Remember me
                            </label>
                            <button type="submit" disabled={processing} className="btn btn-primary py-2">
                                Log in
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
