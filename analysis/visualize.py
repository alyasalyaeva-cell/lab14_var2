import polars as pl
import plotly.express as px
from pathlib import Path

def create_visualizations():
    df = pl.read_parquet("data/weather_clean.parquet")
    output_dir = Path("docs")
    output_dir.mkdir(exist_ok=True)

    city_avg = df.group_by("city").agg([
        pl.col("temp").mean().alias("avg_temp"),
        pl.col("humidity").mean().alias("avg_humidity"),
        pl.col("wind_speed").mean().alias("avg_wind_speed"),
    ]).sort("avg_temp", descending=True)

    fig1 = px.bar(
        city_avg.to_pandas(),
        x="city",
        y="avg_temp",
        title="Average Temperature by City",
        labels={"avg_temp": "Temperature (°C)", "city": "City"},
        color="avg_temp",
        color_continuous_scale="RdYlBu_r",
    )
    fig1.write_html(str(output_dir / "temperature_by_city.html"))
    fig1.write_image(str(output_dir / "temperature_by_city.png"))
    print("Saved temperature bar chart")

    fig2 = px.scatter(
        df.to_pandas(),
        x="humidity",
        y="temp",
        color="city",
        size="wind_speed",
        hover_data=["pressure"],
        title="Temperature vs Humidity by City",
        labels={"humidity": "Humidity (%)", "temp": "Temperature (°C)"},
    )
    fig2.write_html(str(output_dir / "temp_vs_humidity.html"))
    fig2.write_image(str(output_dir / "temp_vs_humidity.png"))
    print("Saved scatter plot")

    desc_counts = df.group_by("description").agg([
        pl.count().alias("count")
    ]).sort("count", descending=True)

    fig3 = px.pie(
        desc_counts.to_pandas(),
        values="count",
        names="description",
        title="Weather Conditions Distribution",
    )
    fig3.write_html(str(output_dir / "weather_conditions.html"))
    fig3.write_image(str(output_dir / "weather_conditions.png"))
    print("Saved pie chart")

    print(f"\nAll visualizations saved to {output_dir.resolve()}")

if __name__ == "__main__":
    create_visualizations()
