type MessageProps = {
  text: string;
  type: "error" | "success";
};

// Message muestra un aviso de error (rojo) o de éxito (verde).
// Si el texto está vacío no muestra nada.
export default function Message({ text, type }: MessageProps) {
  if (text === "") {
    return null;
  }

  const colors =
    type === "error"
      ? "border-red-300 bg-red-50 text-red-800"
      : "border-green-300 bg-green-50 text-green-800";

  return (
    <p role="alert" className={`rounded border px-3 py-2 text-sm ${colors}`}>
      {text}
    </p>
  );
}
