using Shared.Models;
using Microsoft.EntityFrameworkCore;

namespace Shared.Data;

public class PjykContext(DbContextOptions<PjykContext> options) : DbContext(options)
{
    public DbSet<Anime> Anime { get; set; }
    public DbSet<Mapping> Mapping { get; set; }

    protected override void OnConfiguring(DbContextOptionsBuilder optionsBuilder)
    {
        base.OnConfiguring(optionsBuilder);

        optionsBuilder.UseSnakeCaseNamingConvention();
    }

    protected override void ConfigureConventions(ModelConfigurationBuilder configurationBuilder)
    {
        configurationBuilder
            .Properties<Enum>()
            .HaveConversion<string>();
    }
}
