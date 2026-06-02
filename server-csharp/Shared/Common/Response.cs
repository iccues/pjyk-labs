namespace Shared.Common;

public class Response<T>
{
    public bool Success { get; set; }
    public T? Data { get; set; }
    public string? Message { get; set; }
    public string? Code { get; set; }

    public static Response<T> Ok(T data)
    {
        return new Response<T>
        {
            Success = true,
            Data = data
        };
    }

    public static Response<T> Error(string message)
    {
        return new Response<T>
        {
            Success = false,
            Message = message,
        };
    }
}
