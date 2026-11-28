// The app has no pages. Next.js needs a root layout, so this file stays from create-next-app.
export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
