import { Text } from '@/components/catalyst/text';
import { WorldMap, type MapPlace } from '@/components/WorldMap';
import AppLayout from '@/layouts/AppLayout';

type WorldMapProps = {
    turn: number | null;
    capital?: number;
    places?: MapPlace[];
};

export default function WorldMapPage({ turn, capital, places = [] }: WorldMapProps) {
    return (
        <AppLayout title="World map">
            {turn === null ? (
                <Text>Import the starting world with game:import to see its map.</Text>
            ) : (
                <>
                    <Text className="mb-4">
                        Every place and exit as of released turn {turn}. Players never see this page; they see only what
                        their characters have observed. The capital is marked with ★.
                    </Text>
                    <WorldMap places={places} origin={capital} />
                </>
            )}
        </AppLayout>
    );
}
